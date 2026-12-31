package zaincash

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"venus_backend/internal/middleware"
	"venus_backend/internal/subscriptions"
)

// Config holds ZainCash integration settings.
// AllowSimulator defaults strictly to FALSE (fail-closed).
type Config struct {
	Secret         string
	MerchantID     string
	Msisdn         string
	APIURL         string
	RedirectURL    string
	AllowSimulator bool
}

// Handler serves fail-closed ZainCash init, webhook, redirect, and gated simulator routes.
type Handler struct {
	Pool       *pgxpool.Pool
	Cfg        Config
	HTTPClient *http.Client
}

// CallbackClaims represents the signed HS256 payload issued by ZainCash.
type CallbackClaims struct {
	Status  string `json:"status"`
	OrderID string `json:"orderid"`
	ID      string `json:"id"`
	Msg     string `json:"msg"`
	jwt.RegisteredClaims
}

func (h *Handler) httpClient() *http.Client {
	if h.HTTPClient != nil {
		return h.HTTPClient
	}
	return &http.Client{Timeout: 12 * time.Second}
}

func (h *Handler) liveConfigured() bool {
	return h.Cfg.Secret != "" && h.Cfg.MerchantID != "" && h.Cfg.Msisdn != "" && h.Cfg.APIURL != ""
}

// Init handles POST /api/v2/payments/zaincash/init.
// Strictly isolates `purpose`: "wallet_topup" vs "subscription".
func (h *Handler) Init(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	var req struct {
		ClientID  string `json:"client_id"`
		Purpose   string `json:"purpose"`
		AmountIQD int64  `json:"amount_iqd"`
		PlanKey   string `json:"plan_key"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الطلب غير صالحة")
	}

	clientUUID, err := uuid.Parse(strings.TrimSpace(req.ClientID))
	if err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_client_id", "معرف الطلب client_id يجب أن يكون UUID صالحاً")
	}

	purpose := strings.TrimSpace(strings.ToLower(req.Purpose))
	var (
		amount       int64
		planKey      *string
		durationDays *int
		serviceType  string
	)
	switch purpose {
	case "wallet_topup":
		if req.AmountIQD < 1000 {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_amount", "الحد الأدنى لشحن المحفظة هو 1,000 د.ع")
		}
		amount = req.AmountIQD
		serviceType = "VENUS Wallet Topup"
	case "subscription":
		plan, ok := subscriptions.FindPlan(req.PlanKey)
		if !ok {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_plan", "يرجى اختيار باقة اشتراك صالحة")
		}
		amount = plan.PriceIQD
		pk := plan.Key
		dd := plan.DurationDays
		planKey = &pk
		durationDays = &dd
		serviceType = "VENUS Subscription " + plan.Key
	default:
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_purpose", "نوع الدفع purpose يجب أن يكون wallet_topup أو subscription")
	}

	// Idempotently create or fetch the pending order.
	var (
		orderID      int64
		orderStatus  string
		existingTxID *string
	)
	err = h.Pool.QueryRow(c.Context(),
		`INSERT INTO zaincash_orders (client_id, user_id, purpose, amount, plan_key, duration_days, status)
		 VALUES ($1, $2, $3, $4, $5, $6, 'pending')
		 ON CONFLICT (user_id, client_id) DO UPDATE SET updated_at = zaincash_orders.updated_at
		 RETURNING id, status, provider_tx_id`,
		clientUUID, uid, purpose, amount, planKey, durationDays,
	).Scan(&orderID, &orderStatus, &existingTxID)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر إنشاء طلب الدفع")
	}

	// If live gateway credentials are not configured, FAIL CLOSED unless simulator is explicitly enabled.
	if !h.liveConfigured() {
		if !h.Cfg.AllowSimulator {
			return middleware.Fail(c, fiber.StatusServiceUnavailable, "zaincash_unavailable", "بوابة زين كاش غير متاحة حالياً")
		}
		simTxID := fmt.Sprintf("SIM-%d-%s", orderID, clientUUID.String()[:8])
		if existingTxID != nil && *existingTxID != "" {
			simTxID = *existingTxID
		} else {
			_, _ = h.Pool.Exec(c.Context(),
				`UPDATE zaincash_orders SET provider_tx_id = $1, updated_at = NOW() WHERE id = $2`,
				simTxID, orderID,
			)
		}
		return middleware.OK(c, fiber.Map{
			"order_id":        clientUUID.String(),
			"tx_id":           simTxID,
			"purpose":         purpose,
			"amount_iqd":      amount,
			"status":          orderStatus,
			"simulated":       true,
			"payment_url":     fmt.Sprintf("/api/v2/payments/zaincash/simulator?order_id=%s&tx_id=%s", clientUUID.String(), simTxID),
		})
	}

	// Build signed HS256 JWT for live ZainCash init API.
	now := time.Now().UTC()
	claims := jwt.MapClaims{
		"amount":      amount,
		"serviceType": serviceType,
		"msisdn":      h.Cfg.Msisdn,
		"orderId":     clientUUID.String(),
		"redirectUrl": h.Cfg.RedirectURL,
		"iat":         now.Unix(),
		"exp":         now.Add(4 * time.Hour).Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString([]byte(h.Cfg.Secret))
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "jwt_error", "تعذر توقيع طلب الدفع")
	}

	payloadBytes, _ := json.Marshal(map[string]string{
		"token":      signed,
		"merchantId": h.Cfg.MerchantID,
		"lang":       "ar",
	})
	resp, err := h.httpClient().Post(
		strings.TrimRight(h.Cfg.APIURL, "/")+"/transaction/init",
		"application/json",
		bytes.NewReader(payloadBytes),
	)
	if err != nil || resp.StatusCode >= 400 {
		if resp != nil {
			resp.Body.Close()
		}
		if !h.Cfg.AllowSimulator {
			return middleware.Fail(c, fiber.StatusServiceUnavailable, "zaincash_unavailable", "تعذر الاتصال ببوابة زين كاش حالياً، يرجى المحاولة لاحقاً")
		}
		simTxID := fmt.Sprintf("SIM-%d-%s", orderID, clientUUID.String()[:8])
		_, _ = h.Pool.Exec(c.Context(),
			`UPDATE zaincash_orders SET provider_tx_id = $1, updated_at = NOW() WHERE id = $2`,
			simTxID, orderID,
		)
		return middleware.OK(c, fiber.Map{
			"order_id":    clientUUID.String(),
			"tx_id":       simTxID,
			"purpose":     purpose,
			"amount_iqd":  amount,
			"status":      orderStatus,
			"simulated":   true,
			"payment_url": fmt.Sprintf("/api/v2/payments/zaincash/simulator?order_id=%s&tx_id=%s", clientUUID.String(), simTxID),
		})
	}
	defer resp.Body.Close()

	var gw struct {
		ID  string `json:"id"`
		Err any    `json:"err"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&gw); err != nil || strings.TrimSpace(gw.ID) == "" {
		return middleware.Fail(c, fiber.StatusServiceUnavailable, "zaincash_unavailable", "استجابة غير صالحة من بوابة زين كاش")
	}

	_, _ = h.Pool.Exec(c.Context(),
		`UPDATE zaincash_orders SET provider_tx_id = $1, updated_at = NOW() WHERE id = $2`,
		gw.ID, orderID,
	)
	payURL := fmt.Sprintf("%s/transaction/pay?id=%s", strings.TrimRight(h.Cfg.APIURL, "/"), gw.ID)
	return middleware.OK(c, fiber.Map{
		"order_id":    clientUUID.String(),
		"tx_id":       gw.ID,
		"purpose":     purpose,
		"amount_iqd":  amount,
		"status":      orderStatus,
		"simulated":   false,
		"payment_url": payURL,
	})
}

// Simulator handles POST /api/v2/payments/zaincash/simulator.
// ALWAYS returns 403 when ALLOW_ZAINCASH_SIMULATOR != "true".
func (h *Handler) Simulator(c *fiber.Ctx) error {
	if !h.Cfg.AllowSimulator {
		return middleware.Fail(c, fiber.StatusForbidden, "simulator_disabled", "وضع المحاكاة معطل في هذه البيئة")
	}
	if h.Cfg.Secret == "" {
		return middleware.Fail(c, fiber.StatusServiceUnavailable, "zaincash_unconfigured", "مفتاح زين كاش غير مهيأ")
	}
	var req struct {
		OrderID string `json:"order_id"`
		TxID    string `json:"tx_id"`
		Status  string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الطلب غير صالحة")
	}
	status := strings.TrimSpace(strings.ToLower(req.Status))
	if status == "" {
		status = "success"
	}
	claims := CallbackClaims{
		Status:  status,
		OrderID: strings.TrimSpace(req.OrderID),
		ID:      strings.TrimSpace(req.TxID),
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
			ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(10 * time.Minute)),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString([]byte(h.Cfg.Secret))
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "jwt_error", "تعذر توقيع رمز المحاكاة")
	}
	return h.processSignedToken(c, signed)
}

// Webhook handles POST /api/v2/payments/zaincash/webhook.
func (h *Handler) Webhook(c *fiber.Ctx) error {
	var req struct {
		Token string `json:"token"`
	}
	_ = c.BodyParser(&req)
	tokenStr := strings.TrimSpace(req.Token)
	if tokenStr == "" {
		tokenStr = strings.TrimSpace(c.Query("token"))
	}
	return h.processSignedToken(c, tokenStr)
}

// Redirect handles GET /api/v2/payments/zaincash/redirect?token=...
func (h *Handler) Redirect(c *fiber.Ctx) error {
	tokenStr := strings.TrimSpace(c.Query("token"))
	return h.processSignedToken(c, tokenStr)
}

func (h *Handler) processSignedToken(c *fiber.Ctx, tokenStr string) error {
	if tokenStr == "" {
		return middleware.Fail(c, fiber.StatusUnauthorized, "missing_token", "رمز التحقق من زين كاش مفقود")
	}
	if h.Cfg.Secret == "" {
		return middleware.Fail(c, fiber.StatusUnauthorized, "unconfigured_secret", "تعذر التحقق من توقيع زين كاش")
	}

	claims := &CallbackClaims{}
	parsed, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(h.Cfg.Secret), nil
	})
	if err != nil || !parsed.Valid || strings.TrimSpace(claims.OrderID) == "" {
		return middleware.Fail(c, fiber.StatusUnauthorized, "invalid_token", "توقيع إشعار زين كاش غير صالح")
	}

	orderUUID, err := uuid.Parse(strings.TrimSpace(claims.OrderID))
	if err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_order_id", "معرف الطلب غير صالح")
	}

	tx, err := h.Pool.Begin(c.Context())
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر بدء معالجة الإشعار")
	}
	defer tx.Rollback(c.Context())

	var (
		orderID      int64
		userID       int64
		purpose      string
		amount       int64
		planKey      *string
		durationDays *int
		currentState string
	)
	err = tx.QueryRow(c.Context(),
		`SELECT id, user_id, purpose, amount, plan_key, duration_days, status
		 FROM zaincash_orders
		 WHERE client_id = $1 AND deleted_at IS NULL
		 FOR UPDATE`,
		orderUUID,
	).Scan(&orderID, &userID, &purpose, &amount, &planKey, &durationDays, &currentState)
	if errors.Is(err, pgx.ErrNoRows) {
		return middleware.Fail(c, fiber.StatusNotFound, "order_not_found", "طلب الدفع غير موجود")
	}
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر قراءة طلب الدفع")
	}

	// Idempotency: if already paid, never credit or extend twice.
	if currentState == "paid" {
		_ = tx.Commit(c.Context())
		return middleware.OK(c, fiber.Map{
			"order_id":   orderUUID.String(),
			"purpose":    purpose,
			"status":     "paid",
			"idempotent": true,
		})
	}

	cbStatus := strings.TrimSpace(strings.ToLower(claims.Status))
	if cbStatus != "success" && cbStatus != "completed" && cbStatus != "paid" {
		next := "failed"
		if cbStatus == "cancelled" || cbStatus == "canceled" {
			next = "cancelled"
		}
		_, _ = tx.Exec(c.Context(),
			`UPDATE zaincash_orders SET status = $1, updated_at = NOW() WHERE id = $2`,
			next, orderID,
		)
		_ = tx.Commit(c.Context())
		return middleware.OK(c, fiber.Map{
			"order_id": orderUUID.String(),
			"purpose":  purpose,
			"status":   next,
		})
	}

	// STRICT PURPOSE ISOLATION:
	switch purpose {
	case "wallet_topup":
		// ONLY credits users.wallet_balance & logs wallet_transactions. NEVER touches subscriptions!
		var balance int64
		if err := tx.QueryRow(c.Context(),
			`SELECT wallet_balance FROM users WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`,
			userID,
		).Scan(&balance); err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر قفل رصيد المستخدم")
		}
		newBalance := balance + amount
		if _, err := tx.Exec(c.Context(),
			`UPDATE users SET wallet_balance = $1, updated_at = NOW() WHERE id = $2`,
			newBalance, userID,
		); err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تحديث رصيد المحفظة")
		}
		refID := strings.TrimSpace(claims.ID)
		if refID == "" {
			refID = orderUUID.String()
		}
		if _, err := tx.Exec(c.Context(),
			`INSERT INTO wallet_transactions (client_id, user_id, tx_type, amount, balance_before, balance_after, ref_type, ref_id, note)
			 VALUES ($1, $2, 'wallet_topup', $3, $4, $5, 'zaincash', $6, 'شحن المحفظة عبر زين كاش')
			 ON CONFLICT (user_id, client_id) DO NOTHING`,
			orderUUID, userID, amount, balance, newBalance, refID,
		); err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تسجيل حركة المحفظة")
		}

	case "subscription":
		// ONLY extends users.subscription_expires_at & logs subscriptions. NEVER touches wallet_balance!
		if planKey == nil || durationDays == nil || *durationDays <= 0 {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_order_plan", "بيانات باقة الطلب غير مكتملة")
		}
		var currentExpiry *time.Time
		if err := tx.QueryRow(c.Context(),
			`SELECT subscription_expires_at FROM users WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`,
			userID,
		).Scan(&currentExpiry); err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر قفل حساب الاشتراك")
		}
		now := time.Now().UTC()
		base := now
		if currentExpiry != nil && currentExpiry.After(now) {
			base = currentExpiry.UTC()
		}
		newExpiry := base.Add(time.Duration(*durationDays) * 24 * time.Hour)
		if _, err := tx.Exec(c.Context(),
			`UPDATE users SET plan_key = $1, subscription_expires_at = $2, updated_at = NOW() WHERE id = $3`,
			*planKey, newExpiry, userID,
		); err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تمديد الاشتراك")
		}
		refID := strings.TrimSpace(claims.ID)
		if refID == "" {
			refID = orderUUID.String()
		}
		if _, err := tx.Exec(c.Context(),
			`INSERT INTO subscriptions (client_id, user_id, plan_key, amount, provider, provider_ref, status, started_at, expires_at)
			 VALUES ($1, $2, $3, $4, 'zaincash', $5, 'active', $6, $7)
			 ON CONFLICT (user_id, client_id) DO NOTHING`,
			orderUUID, userID, *planKey, amount, refID, base, newExpiry,
		); err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تسجيل الاشتراك")
		}
	default:
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_purpose", "نوع العملية غير مدعوم")
	}

	var provTx *string
	if idStr := strings.TrimSpace(claims.ID); idStr != "" {
		provTx = &idStr
	}
	if _, err := tx.Exec(c.Context(),
		`UPDATE zaincash_orders
		 SET status = 'paid', provider_tx_id = COALESCE($1, provider_tx_id), processed_at = NOW(), updated_at = NOW()
		 WHERE id = $2`,
		provTx, orderID,
	); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر إغلاق طلب الدفع")
	}

	if err := tx.Commit(c.Context()); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حفظ نتيجة الدفع")
	}

	return middleware.OK(c, fiber.Map{
		"order_id":   orderUUID.String(),
		"purpose":    purpose,
		"amount_iqd": amount,
		"status":     "paid",
		"idempotent": false,
	})
}
