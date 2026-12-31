package subscriptions

import (
	"errors"
	"math"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"venus_backend/internal/middleware"
)

// Plan describes an official VENUS POS subscription tier (integer IQD).
type Plan struct {
	Key          string   `json:"plan_key"`
	NameAr       string   `json:"name_ar"`
	DurationDays int      `json:"duration_days"`
	PriceIQD     int64    `json:"price_iqd"`
	BadgeAr      string   `json:"badge_ar"`
	FeaturesAr   []string `json:"features_ar"`
}

// OfficialPlans returns the canonical 3 VENUS POS plans.
func OfficialPlans() []Plan {
	return []Plan{
		{
			Key:          "super_economy",
			NameAr:       "سوبر اقتصادي",
			DurationDays: 30,
			PriceIQD:     15000,
			BadgeAr:      "شهري",
			FeaturesAr: []string{
				"إدارة الديون والأقساط غير المحدودة",
				"بيع الخطوط والمخزون والمصاريف اليومية",
				"مزامنة سحابية آمنة وطباعة حرارية",
			},
		},
		{
			Key:          "plus",
			NameAr:       "بلص",
			DurationDays: 180,
			PriceIQD:     55000,
			BadgeAr:      "الأكثر طلباً",
			FeaturesAr: []string{
				"جميع مزايا الباقة الاقتصادية",
				"خصم كبير لمدة 6 أشهر كاملة",
				"أولوية في الدعم الفني والتحديثات",
			},
		},
		{
			Key:          "business",
			NameAr:       "أعمال",
			DurationDays: 365,
			PriceIQD:     125000,
			BadgeAr:      "سنوي VIP",
			FeaturesAr: []string{
				"جميع مزايا بلص لمدة سنة كاملة",
				"تقارير أرباح ومصاريف تفصيلية",
				"دعم مباشر وتكامل كامل مع خزنة البطاقات",
			},
		},
	}
}

// FindPlan locates an official plan by key.
func FindPlan(key string) (Plan, bool) {
	k := strings.TrimSpace(strings.ToLower(key))
	for _, p := range OfficialPlans() {
		if p.Key == k {
			return p, true
		}
	}
	return Plan{}, false
}

// Handler serves /api/v2/subscriptions endpoints.
type Handler struct {
	Pool *pgxpool.Pool
}

// SubscriptionDTO represents a subscription ledger entry.
type SubscriptionDTO struct {
	ID          int64      `json:"id"`
	ClientID    string     `json:"client_id"`
	PlanKey     string     `json:"plan_key"`
	Amount      int64      `json:"amount"`
	Provider    string     `json:"provider"`
	ProviderRef *string    `json:"provider_ref,omitempty"`
	Status      string     `json:"status"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

func computeDaysRemaining(exp *time.Time) (int, bool) {
	if exp == nil {
		return 0, false
	}
	now := time.Now().UTC()
	if !exp.After(now) {
		return 0, false
	}
	days := int(math.Ceil(exp.Sub(now).Hours() / 24.0))
	if days < 1 {
		days = 1
	}
	return days, true
}

// ListPlans handles public GET /api/v2/subscriptions/plans.
func (h *Handler) ListPlans(c *fiber.Ctx) error {
	return middleware.OK(c, fiber.Map{
		"plans": OfficialPlans(),
	})
}

// Status handles GET /api/v2/subscriptions/status.
func (h *Handler) Status(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	return h.buildStatusResponse(c, uid)
}

func (h *Handler) buildStatusResponse(c *fiber.Ctx, uid int64) error {
	var (
		planKey       string
		expiresAt     *time.Time
		walletBalance int64
	)
	if err := h.Pool.QueryRow(c.Context(),
		`SELECT plan_key, subscription_expires_at, wallet_balance
		 FROM users WHERE id = $1 AND deleted_at IS NULL`,
		uid,
	).Scan(&planKey, &expiresAt, &walletBalance); err != nil {
		return middleware.Fail(c, fiber.StatusNotFound, "user_not_found", "المستخدم غير موجود")
	}

	daysRemaining, isActive := computeDaysRemaining(expiresAt)

	rows, err := h.Pool.Query(c.Context(),
		`SELECT id, client_id::text, plan_key, amount, provider, provider_ref, status, started_at, expires_at, created_at
		 FROM subscriptions
		 WHERE user_id = $1 AND deleted_at IS NULL
		 ORDER BY created_at DESC, id DESC
		 LIMIT 30`,
		uid,
	)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر جلب سجل الاشتراكات")
	}
	defer rows.Close()

	history := make([]SubscriptionDTO, 0)
	for rows.Next() {
		var s SubscriptionDTO
		if err := rows.Scan(
			&s.ID, &s.ClientID, &s.PlanKey, &s.Amount, &s.Provider,
			&s.ProviderRef, &s.Status, &s.StartedAt, &s.ExpiresAt, &s.CreatedAt,
		); err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "scan_error", "تعذر قراءة سجل الاشتراكات")
		}
		history = append(history, s)
	}

	return middleware.OK(c, fiber.Map{
		"plan_key":                planKey,
		"subscription_expires_at": expiresAt,
		"days_remaining":          daysRemaining,
		"is_active":               isActive,
		"wallet_balance":          walletBalance,
		"history":                 history,
	})
}

// Redeem handles POST /api/v2/subscriptions/redeem (atomic, single-use FOR UPDATE).
func (h *Handler) Redeem(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	var req struct {
		Code string `json:"code"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الطلب غير صالحة")
	}
	code := strings.ToUpper(strings.TrimSpace(req.Code))
	if code == "" {
		return middleware.Fail(c, fiber.StatusBadRequest, "validation_error", "يرجى إدخال كود التفعيل")
	}

	tx, err := h.Pool.Begin(c.Context())
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر بدء عملية التفعيل")
	}
	defer tx.Rollback(c.Context())

	var (
		codeID       int64
		planKey      string
		durationDays int
		priceAmount  int64
		redeemedByID *int64
	)
	err = tx.QueryRow(c.Context(),
		`SELECT id, plan_key, duration_days, price_amount, redeemed_by_id
		 FROM activation_codes
		 WHERE UPPER(code) = $1 AND deleted_at IS NULL
		 FOR UPDATE`,
		code,
	).Scan(&codeID, &planKey, &durationDays, &priceAmount, &redeemedByID)
	if errors.Is(err, pgx.ErrNoRows) {
		return middleware.Fail(c, fiber.StatusNotFound, "code_not_found", "كود التفعيل غير صحيح أو غير موجود")
	}
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر التحقق من كود التفعيل")
	}
	if redeemedByID != nil {
		return middleware.Fail(c, fiber.StatusConflict, "code_already_used", "تم استخدام كود التفعيل هذا مسبقاً")
	}

	var currentExpiry *time.Time
	if err := tx.QueryRow(c.Context(),
		`SELECT subscription_expires_at FROM users WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`,
		uid,
	).Scan(&currentExpiry); err != nil {
		return middleware.Fail(c, fiber.StatusNotFound, "user_not_found", "المستخدم غير موجود")
	}

	now := time.Now().UTC()
	base := now
	if currentExpiry != nil && currentExpiry.After(now) {
		base = currentExpiry.UTC()
	}
	newExpiry := base.Add(time.Duration(durationDays) * 24 * time.Hour)

	if _, err := tx.Exec(c.Context(),
		`UPDATE activation_codes
		 SET redeemed_by_id = $1, redeemed_at = NOW(), updated_at = NOW()
		 WHERE id = $2`,
		uid, codeID,
	); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر استهلاك كود التفعيل")
	}

	if _, err := tx.Exec(c.Context(),
		`UPDATE users
		 SET plan_key = $1, subscription_expires_at = $2, updated_at = NOW()
		 WHERE id = $3`,
		planKey, newExpiry, uid,
	); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تمديد الاشتراك")
	}

	subCID := uuid.New()
	if _, err := tx.Exec(c.Context(),
		`INSERT INTO subscriptions (client_id, user_id, plan_key, amount, provider, provider_ref, status, started_at, expires_at)
		 VALUES ($1, $2, $3, $4, 'activation_code', $5, 'active', $6, $7)`,
		subCID, uid, planKey, priceAmount, code, base, newExpiry,
	); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تسجيل الاشتراك")
	}

	if err := tx.Commit(c.Context()); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حفظ عملية التفعيل")
	}

	return h.buildStatusResponse(c, uid)
}

// BuyWithWallet handles POST /api/v2/subscriptions/buy-with-wallet (atomic & idempotent on user_id, client_id).
func (h *Handler) BuyWithWallet(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	var req struct {
		ClientID string `json:"client_id"`
		PlanKey  string `json:"plan_key"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الطلب غير صالحة")
	}
	clientUUID, err := uuid.Parse(strings.TrimSpace(req.ClientID))
	if err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_client_id", "معرف الطلب client_id يجب أن يكون UUID صالحاً")
	}
	plan, ok := FindPlan(req.PlanKey)
	if !ok {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_plan", "الباقة المطلوبة غير صالحة")
	}

	tx, err := h.Pool.Begin(c.Context())
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر بدء عملية الشراء")
	}
	defer tx.Rollback(c.Context())

	// Idempotency check FIRST before touching wallet_balance.
	var existingSubID int64
	err = tx.QueryRow(c.Context(),
		`SELECT id FROM subscriptions WHERE user_id = $1 AND client_id = $2`,
		uid, clientUUID,
	).Scan(&existingSubID)
	if err == nil {
		_ = tx.Commit(c.Context())
		return h.buildStatusResponse(c, uid)
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر التحقق من تكرار الطلب")
	}

	var (
		balance       int64
		currentExpiry *time.Time
	)
	if err := tx.QueryRow(c.Context(),
		`SELECT wallet_balance, subscription_expires_at
		 FROM users WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`,
		uid,
	).Scan(&balance, &currentExpiry); err != nil {
		return middleware.Fail(c, fiber.StatusNotFound, "user_not_found", "المستخدم غير موجود")
	}
	if balance < plan.PriceIQD {
		return middleware.Fail(c, fiber.StatusBadRequest, "insufficient_balance", "رصيد المحفظة غير كافٍ لتفعيل هذه الباقة")
	}

	newBalance := balance - plan.PriceIQD
	now := time.Now().UTC()
	base := now
	if currentExpiry != nil && currentExpiry.After(now) {
		base = currentExpiry.UTC()
	}
	newExpiry := base.Add(time.Duration(plan.DurationDays) * 24 * time.Hour)

	if _, err := tx.Exec(c.Context(),
		`UPDATE users
		 SET wallet_balance = $1, plan_key = $2, subscription_expires_at = $3, updated_at = NOW()
		 WHERE id = $4`,
		newBalance, plan.Key, newExpiry, uid,
	); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تحديث رصيد المحفظة والاشتراك")
	}

	note := "تفعيل باقة " + plan.NameAr + " من المحفظة"
	if _, err := tx.Exec(c.Context(),
		`INSERT INTO wallet_transactions (client_id, user_id, tx_type, amount, balance_before, balance_after, ref_type, ref_id, note)
		 VALUES ($1, $2, 'subscription_purchase', $3, $4, $5, 'subscription', $6, $7)`,
		clientUUID, uid, plan.PriceIQD, balance, newBalance, plan.Key, note,
	); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تسجيل حركة المحفظة")
	}

	if _, err := tx.Exec(c.Context(),
		`INSERT INTO subscriptions (client_id, user_id, plan_key, amount, provider, provider_ref, status, started_at, expires_at)
		 VALUES ($1, $2, $3, $4, 'wallet', $5, 'active', $6, $7)`,
		clientUUID, uid, plan.Key, plan.PriceIQD, clientUUID.String(), base, newExpiry,
	); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تسجيل الاشتراك")
	}

	if err := tx.Commit(c.Context()); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حفظ عملية الاشتراك")
	}

	return h.buildStatusResponse(c, uid)
}
