package admin

import (
	"crypto/rand"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"venus_backend/internal/auth"
	"venus_backend/internal/backups"
	"venus_backend/internal/config"
	"venus_backend/internal/middleware"
	"venus_backend/internal/subscriptions"
	"venus_backend/internal/vault"
)

// Handler serves all 7-tab executive admin endpoints under /api/v2/admin.
// Strictly excludes internal system accounts (`role = 'system'` or `%@venus.internal`).
type Handler struct {
	Pool    *pgxpool.Pool
	Vault   *vault.Cipher
	Backups *backups.Service
	Cfg     config.Config
}

const realSubscriberFilter = `deleted_at IS NULL AND role NOT IN ('admin', 'superadmin', 'system') AND LOWER(email) NOT LIKE '%@venus.internal'`

func baghdadStartOfTodayUTC() time.Time {
	loc, err := time.LoadLocation("Asia/Baghdad")
	if err != nil {
		loc = time.FixedZone("UTC+3", 3*3600)
	}
	now := time.Now().In(loc)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc).UTC()
}

func normalizePlainString(raw any) string {
	switch v := raw.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(v)
	case bool:
		if v {
			return "true"
		}
		return "false"
	case float64:
		if v == float64(int64(v)) {
			return strconv.FormatInt(int64(v), 10)
		}
		return strconv.FormatFloat(v, 'f', -1, 64)
	case map[string]any:
		for _, k := range []string{"message", "text", "value"} {
			if s, ok := v[k].(string); ok {
				return strings.TrimSpace(s)
			}
		}
		return ""
	default:
		return strings.TrimSpace(fmt.Sprint(v))
	}
}

func randomCodePart(length int) string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	out := make([]byte, length)
	for i := range out {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			out[i] = alphabet[i%len(alphabet)]
			continue
		}
		out[i] = alphabet[n.Int64()]
	}
	return string(out)
}

// ============================================================================
// PUBLIC APP RELEASE METADATA (GET /api/v2/app-release)
// ============================================================================

// AppRelease returns live APK download metadata for the /download center.
func (h *Handler) AppRelease(c *fiber.Ctx) error {
	return middleware.OK(c, fiber.Map{
		"version":      h.Cfg.AppReleaseVersion,
		"build":        h.Cfg.AppReleaseBuild,
		"release_date": h.Cfg.AppReleaseDate,
		"arm64_url":    h.Cfg.AppArm64URL,
		"arm32_url":    h.Cfg.AppArm32URL,
		"arm64_size":   h.Cfg.AppArm64Size,
		"arm64_sha256": h.Cfg.AppArm64Sha256,
		"changelog": []string{
			"ترقية فاخرة لواجهات الديون والبطاقات والخطوط والإعدادات بتصميم مصرفي متكامل",
			"تحكم عن بُعد كامل من لوحة الإدارة (إظهار/إخفاء الشركات والوحدات وإشعار مباشر)",
			"حساب تلقائي للأقساط الشهرية مع تقريب إلى 250 د.ع وتسجيل خروج فوري",
			"إصلاح شامل لماسح الباركود برسائل عربية واضحة وزر فلاش وإدخال يدوي",
		},
	})
}

// ============================================================================
// TAB 1: الرئيسية (GET /api/v2/admin/stats)
// ============================================================================

func (h *Handler) Stats(c *fiber.Ctx) error {
	todayStart := baghdadStartOfTodayUTC()

	var (
		totalSubscribers    int64
		activeSubscriptions int64
		totalWalletBalance  int64
		todaySimProfit      int64
		todayCardProfit     int64
		todaySimCount       int64
		todayCardCount      int64
		openTickets         int64
		availableVouchers   int64
	)

	if err := h.Pool.QueryRow(c.Context(),
		`SELECT COUNT(*),
		        COUNT(*) FILTER (WHERE subscription_expires_at IS NOT NULL AND subscription_expires_at > NOW()),
		        COALESCE(SUM(wallet_balance), 0)
		 FROM users
		 WHERE `+realSubscriberFilter,
	).Scan(&totalSubscribers, &activeSubscriptions, &totalWalletBalance); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حساب إحصائيات المشتركين")
	}

	_ = h.Pool.QueryRow(c.Context(),
		`SELECT COALESCE(SUM(net_profit), 0), COUNT(*)
		 FROM sim_sales WHERE deleted_at IS NULL AND sold_at >= $1`,
		todayStart,
	).Scan(&todaySimProfit, &todaySimCount)

	_ = h.Pool.QueryRow(c.Context(),
		`SELECT COALESCE(SUM(profit_amount), 0), COUNT(*)
		 FROM credit_sales WHERE deleted_at IS NULL AND sold_at >= $1`,
		todayStart,
	).Scan(&todayCardProfit, &todayCardCount)

	_ = h.Pool.QueryRow(c.Context(),
		`SELECT COUNT(*) FROM tickets WHERE deleted_at IS NULL AND status = 'open'`,
	).Scan(&openTickets)

	_ = h.Pool.QueryRow(c.Context(),
		`SELECT COUNT(*) FROM vouchers WHERE deleted_at IS NULL AND status = 'available'`,
	).Scan(&availableVouchers)

	rows, err := h.Pool.Query(c.Context(),
		`SELECT id, full_name, shop_name, phone, plan_key, wallet_balance, created_at
		 FROM users
		 WHERE `+realSubscriberFilter+`
		 ORDER BY created_at DESC
		 LIMIT 8`,
	)
	recent := make([]fiber.Map, 0)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var (
				id        int64
				fullName  string
				shopName  string
				phone     string
				planKey   string
				bal       int64
				createdAt time.Time
			)
			if scanErr := rows.Scan(&id, &fullName, &shopName, &phone, &planKey, &bal, &createdAt); scanErr == nil {
				recent = append(recent, fiber.Map{
					"id":             id,
					"full_name":      fullName,
					"shop_name":      shopName,
					"phone":          phone,
					"plan_key":       planKey,
					"wallet_balance": bal,
					"created_at":     createdAt,
				})
			}
		}
	}

	return middleware.OK(c, fiber.Map{
		"total_subscribers":    totalSubscribers,
		"active_subscriptions": activeSubscriptions,
		"total_wallet_balance": totalWalletBalance,
		"today_sales_count":    todaySimCount + todayCardCount,
		"today_profit":         todaySimProfit + todayCardProfit,
		"open_tickets":         openTickets,
		"available_vouchers":   availableVouchers,
		"recent_subscribers":   recent,
	})
}

// ============================================================================
// TAB 2: المشتركين (/api/v2/admin/users)
// ============================================================================

type adminUserDTO struct {
	ID                    int64      `json:"id"`
	FullName              string     `json:"full_name"`
	ShopName              string     `json:"shop_name"`
	Phone                 string     `json:"phone"`
	Email                 string     `json:"email"`
	Role                  string     `json:"role"`
	WalletBalance         int64      `json:"wallet_balance"`
	PlanKey               string     `json:"plan_key"`
	SubscriptionExpiresAt *time.Time `json:"subscription_expires_at,omitempty"`
	DeviceID              *string    `json:"device_id,omitempty"`
	DeviceLocked          bool       `json:"device_locked"`
	IsActive              bool       `json:"is_active"`
	CreatedAt             time.Time  `json:"created_at"`
}

func (h *Handler) ListUsers(c *fiber.Ctx) error {
	q := strings.ToLower(strings.TrimSpace(c.Query("q")))
	filter := strings.TrimSpace(c.Query("filter"))

	clauses := []string{
		"deleted_at IS NULL",
		"role != 'system'",
		"LOWER(email) NOT LIKE '%@venus.internal'",
	}
	args := []any{}

	switch filter {
	case "subscribers":
		clauses = append(clauses, "role = 'subscriber'")
	case "active":
		clauses = append(clauses, "is_active = TRUE AND subscription_expires_at IS NOT NULL AND subscription_expires_at > NOW()")
	case "locked":
		clauses = append(clauses, "device_locked = TRUE")
	case "inactive":
		clauses = append(clauses, "is_active = FALSE")
	}

	if q != "" {
		args = append(args, "%"+q+"%")
		p := len(args)
		clauses = append(clauses, fmt.Sprintf("(LOWER(full_name) LIKE $%d OR LOWER(shop_name) LIKE $%d OR LOWER(email) LIKE $%d OR phone LIKE $%d)", p, p, p, p))
	}

	sql := `SELECT id, full_name, shop_name, phone, email, role, wallet_balance, plan_key,
	               subscription_expires_at, device_id, device_locked, is_active, created_at
	        FROM users
	        WHERE ` + strings.Join(clauses, " AND ") + `
	        ORDER BY created_at DESC, id DESC
	        LIMIT 500`

	rows, err := h.Pool.Query(c.Context(), sql, args...)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر جلب قائمة المشتركين")
	}
	defer rows.Close()

	users := make([]adminUserDTO, 0)
	for rows.Next() {
		var u adminUserDTO
		if err := rows.Scan(
			&u.ID, &u.FullName, &u.ShopName, &u.Phone, &u.Email, &u.Role,
			&u.WalletBalance, &u.PlanKey, &u.SubscriptionExpiresAt,
			&u.DeviceID, &u.DeviceLocked, &u.IsActive, &u.CreatedAt,
		); err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "scan_error", "تعذر قراءة بيانات المشترك")
		}
		users = append(users, u)
	}
	return middleware.OK(c, fiber.Map{"users": users})
}

func (h *Handler) CreateUser(c *fiber.Ctx) error {
	var req struct {
		FullName string `json:"full_name"`
		ShopName string `json:"shop_name"`
		Phone    string `json:"phone"`
		Email    string `json:"email"`
		Password string `json:"password"`
		PlanKey  string `json:"plan_key"`
		Days     int    `json:"days"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الطلب غير صالحة")
	}
	phone, ok := auth.NormalizeIraqPhone(req.Phone)
	if !ok {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_phone", "رقم الهاتف العراقي غير صالح")
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" || !strings.Contains(email, "@") {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_email", "البريد الإلكتروني غير صالح")
	}
	if strings.TrimSpace(req.FullName) == "" || strings.TrimSpace(req.ShopName) == "" || len(req.Password) < 6 {
		return middleware.Fail(c, fiber.StatusBadRequest, "validation_error", "الاسم والمتجر وكلمة المرور (6 أحرف فأكثر) مطلوبة")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "hash_error", "تعذر تشفير كلمة المرور")
	}
	planKey := strings.TrimSpace(req.PlanKey)
	if planKey == "" {
		planKey = "trial"
	}
	days := req.Days
	if days <= 0 {
		days = 7
	}
	exp := time.Now().UTC().Add(time.Duration(days) * 24 * time.Hour)

	var u adminUserDTO
	err = h.Pool.QueryRow(c.Context(),
		`INSERT INTO users (full_name, shop_name, phone, email, password_hash, role, plan_key, subscription_expires_at, is_active)
		 VALUES ($1, $2, $3, $4, $5, 'subscriber', $6, $7, TRUE)
		 RETURNING id, full_name, shop_name, phone, email, role, wallet_balance, plan_key,
		           subscription_expires_at, device_id, device_locked, is_active, created_at`,
		strings.TrimSpace(req.FullName), strings.TrimSpace(req.ShopName), phone, email, string(hash), planKey, exp,
	).Scan(
		&u.ID, &u.FullName, &u.ShopName, &u.Phone, &u.Email, &u.Role,
		&u.WalletBalance, &u.PlanKey, &u.SubscriptionExpiresAt,
		&u.DeviceID, &u.DeviceLocked, &u.IsActive, &u.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return middleware.Fail(c, fiber.StatusConflict, "duplicate_account", "البريد أو رقم الهاتف مسجل مسبقاً")
		}
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر إنشاء المشترك")
	}
	return middleware.Created(c, fiber.Map{"user": u})
}

func (h *Handler) UpdateUser(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_id", "معرف المشترك غير صالح")
	}
	var req struct {
		FullName  *string `json:"full_name"`
		ShopName  *string `json:"shop_name"`
		PlanKey   *string `json:"plan_key"`
		IsActive  *bool   `json:"is_active"`
		ExtendDay int     `json:"extend_days"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الطلب غير صالحة")
	}

	var u adminUserDTO
	err = h.Pool.QueryRow(c.Context(),
		`UPDATE users
		 SET full_name = COALESCE($1, full_name),
		     shop_name = COALESCE($2, shop_name),
		     plan_key = COALESCE($3, plan_key),
		     is_active = COALESCE($4, is_active),
		     subscription_expires_at = CASE
		         WHEN $5 > 0 THEN GREATEST(NOW(), COALESCE(subscription_expires_at, NOW())) + ($5 || ' days')::interval
		         ELSE subscription_expires_at
		     END,
		     updated_at = NOW()
		 WHERE id = $6 AND deleted_at IS NULL AND role != 'system' AND LOWER(email) NOT LIKE '%@venus.internal'
		 RETURNING id, full_name, shop_name, phone, email, role, wallet_balance, plan_key,
		           subscription_expires_at, device_id, device_locked, is_active, created_at`,
		req.FullName, req.ShopName, req.PlanKey, req.IsActive, req.ExtendDay, id,
	).Scan(
		&u.ID, &u.FullName, &u.ShopName, &u.Phone, &u.Email, &u.Role,
		&u.WalletBalance, &u.PlanKey, &u.SubscriptionExpiresAt,
		&u.DeviceID, &u.DeviceLocked, &u.IsActive, &u.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return middleware.Fail(c, fiber.StatusNotFound, "user_not_found", "المشترك غير موجود")
	}
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تحديث بيانات المشترك")
	}
	return middleware.OK(c, fiber.Map{"user": u})
}

func (h *Handler) ToggleDeviceLock(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_id", "معرف المشترك غير صالح")
	}
	var req struct {
		Locked      bool `json:"locked"`
		ClearDevice bool `json:"clear_device"`
	}
	_ = c.BodyParser(&req)

	var locked bool
	err = h.Pool.QueryRow(c.Context(),
		`UPDATE users
		 SET device_locked = $1,
		     device_id = CASE WHEN $2 THEN NULL ELSE device_id END,
		     updated_at = NOW()
		 WHERE id = $3 AND deleted_at IS NULL AND role != 'system'
		 RETURNING device_locked`,
		req.Locked, req.ClearDevice, id,
	).Scan(&locked)
	if errors.Is(err, pgx.ErrNoRows) {
		return middleware.Fail(c, fiber.StatusNotFound, "user_not_found", "المشترك غير موجود")
	}
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تحديث قفل الجهاز")
	}
	return middleware.OK(c, fiber.Map{"id": id, "device_locked": locked})
}

// SoftDeleteUser performs SOFT DELETE ONLY (`deleted_at = NOW()`).
func (h *Handler) SoftDeleteUser(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_id", "معرف المشترك غير صالح")
	}
	var deletedAt time.Time
	err = h.Pool.QueryRow(c.Context(),
		`UPDATE users
		 SET deleted_at = NOW(), is_active = FALSE, updated_at = NOW()
		 WHERE id = $1 AND deleted_at IS NULL AND role NOT IN ('admin', 'superadmin', 'system') AND LOWER(email) NOT LIKE '%@venus.internal'
		 RETURNING deleted_at`,
		id,
	).Scan(&deletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return middleware.Fail(c, fiber.StatusNotFound, "user_not_found", "المشترك غير موجود أو محمي")
	}
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر أرشفة المشترك")
	}
	return middleware.OK(c, fiber.Map{"id": id, "deleted_at": deletedAt})
}

func (h *Handler) ExportUsersCSV(c *fiber.Ctx) error {
	rows, err := h.Pool.Query(c.Context(),
		`SELECT id, full_name, shop_name, phone, email, plan_key, wallet_balance, is_active, created_at
		 FROM users
		 WHERE `+realSubscriberFilter+`
		 ORDER BY id ASC`,
	)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تصدير المشتركين")
	}
	defer rows.Close()

	var buf strings.Builder
	buf.WriteString("\xEF\xBB\xBF") // UTF-8 BOM for Excel Arabic compatibility
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"المعرف", "الاسم", "المتجر", "الهاتف", "البريد", "الباقة", "رصيد المحفظة", "الحالة", "تاريخ التسجيل"})
	for rows.Next() {
		var (
			id        int64
			name      string
			shop      string
			phone     string
			email     string
			plan      string
			bal       int64
			active    bool
			createdAt time.Time
		)
		if err := rows.Scan(&id, &name, &shop, &phone, &email, &plan, &bal, &active, &createdAt); err == nil {
			status := "فعال"
			if !active {
				status = "موقوف"
			}
			_ = w.Write([]string{
				strconv.FormatInt(id, 10),
				name,
				shop,
				phone,
				email,
				plan,
				strconv.FormatInt(bal, 10),
				status,
				createdAt.Format("2006-01-02"),
			})
		}
	}
	w.Flush()
	c.Set(fiber.HeaderContentType, "text/csv; charset=utf-8")
	c.Set(fiber.HeaderContentDisposition, `attachment; filename="venus-subscribers.csv"`)
	return c.SendString(buf.String())
}

// ============================================================================
// TAB 3: الباقات وأكواد التفعيل
// ============================================================================

func (h *Handler) ListPlans(c *fiber.Ctx) error {
	plans := subscriptions.OfficialPlans()
	rows, err := h.Pool.Query(c.Context(),
		`SELECT plan_key, name_ar, duration_days, price_iqd, badge_ar FROM plan_overrides`,
	)
	if err == nil {
		defer rows.Close()
		overrides := map[string]subscriptions.Plan{}
		for rows.Next() {
			var p subscriptions.Plan
			if scanErr := rows.Scan(&p.Key, &p.NameAr, &p.DurationDays, &p.PriceIQD, &p.BadgeAr); scanErr == nil {
				overrides[p.Key] = p
			}
		}
		for i := range plans {
			if ov, ok := overrides[plans[i].Key]; ok {
				plans[i].NameAr = ov.NameAr
				plans[i].DurationDays = ov.DurationDays
				plans[i].PriceIQD = ov.PriceIQD
				plans[i].BadgeAr = ov.BadgeAr
			}
		}
	}
	return middleware.OK(c, fiber.Map{"plans": plans})
}

func (h *Handler) UpdatePlan(c *fiber.Ctx) error {
	key := strings.TrimSpace(c.Params("plan_key"))
	base, ok := subscriptions.FindPlan(key)
	if !ok {
		return middleware.Fail(c, fiber.StatusNotFound, "plan_not_found", "الباقة غير موجودة")
	}
	var req struct {
		NameAr       string `json:"name_ar"`
		DurationDays int    `json:"duration_days"`
		PriceIQD     int64  `json:"price_iqd"`
		BadgeAr      string `json:"badge_ar"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الباقة غير صالحة")
	}
	name := strings.TrimSpace(req.NameAr)
	if name == "" {
		name = base.NameAr
	}
	days := req.DurationDays
	if days <= 0 {
		days = base.DurationDays
	}
	price := req.PriceIQD
	if price < 0 {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_price", "السعر لا يمكن أن يكون سالباً")
	}
	badge := strings.TrimSpace(req.BadgeAr)
	if badge == "" {
		badge = base.BadgeAr
	}

	if _, err := h.Pool.Exec(c.Context(),
		`INSERT INTO plan_overrides (plan_key, name_ar, duration_days, price_iqd, badge_ar, updated_at)
		 VALUES ($1, $2, $3, $4, $5, NOW())
		 ON CONFLICT (plan_key) DO UPDATE SET
		   name_ar = EXCLUDED.name_ar,
		   duration_days = EXCLUDED.duration_days,
		   price_iqd = EXCLUDED.price_iqd,
		   badge_ar = EXCLUDED.badge_ar,
		   updated_at = NOW()`,
		key, name, days, price, badge,
	); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حفظ تعديل الباقة")
	}
	return h.ListPlans(c)
}

func (h *Handler) ListActivationCodes(c *fiber.Ctx) error {
	rows, err := h.Pool.Query(c.Context(),
		`SELECT id, code, plan_key, duration_days, price_amount, redeemed_by_id, redeemed_at, created_at
		 FROM activation_codes
		 WHERE deleted_at IS NULL
		 ORDER BY created_at DESC, id DESC
		 LIMIT 200`,
	)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر جلب أكواد التفعيل")
	}
	defer rows.Close()
	out := make([]fiber.Map, 0)
	for rows.Next() {
		var (
			id           int64
			code         string
			planKey      string
			days         int
			price        int64
			redeemedByID *int64
			redeemedAt   *time.Time
			createdAt    time.Time
		)
		if err := rows.Scan(&id, &code, &planKey, &days, &price, &redeemedByID, &redeemedAt, &createdAt); err == nil {
			out = append(out, fiber.Map{
				"id":             id,
				"code":           code,
				"plan_key":       planKey,
				"duration_days":  days,
				"price_amount":   price,
				"redeemed":       redeemedByID != nil,
				"redeemed_by_id": redeemedByID,
				"redeemed_at":    redeemedAt,
				"created_at":     createdAt,
			})
		}
	}
	return middleware.OK(c, fiber.Map{"codes": out})
}

func (h *Handler) GenerateActivationCodes(c *fiber.Ctx) error {
	var req struct {
		PlanKey string `json:"plan_key"`
		Count   int    `json:"count"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الطلب غير صالحة")
	}
	plan, ok := subscriptions.FindPlan(req.PlanKey)
	if !ok {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_plan", "الباقة المطلوبة غير صالحة")
	}
	count := req.Count
	if count <= 0 || count > 100 {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_count", "العدد يجب أن يكون بين 1 و 100")
	}

	codes := make([]string, 0, count)
	for i := 0; i < count; i++ {
		code := fmt.Sprintf("VENUS-%s-%s", randomCodePart(4), randomCodePart(4))
		if _, err := h.Pool.Exec(c.Context(),
			`INSERT INTO activation_codes (client_id, code, plan_key, duration_days, price_amount)
			 VALUES ($1, $2, $3, $4, $5)`,
			uuid.New(), code, plan.Key, plan.DurationDays, plan.PriceIQD,
		); err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر توليد أكواد التفعيل")
		}
		codes = append(codes, code)
	}
	return middleware.Created(c, fiber.Map{"codes": codes, "plan_key": plan.Key})
}

// ============================================================================
// TAB 4: المحافظ (/api/v2/admin/wallets)
// ============================================================================

func (h *Handler) ListWallets(c *fiber.Ctx) error {
	rows, err := h.Pool.Query(c.Context(),
		`SELECT id, full_name, shop_name, phone, email, wallet_balance
		 FROM users
		 WHERE `+realSubscriberFilter+`
		 ORDER BY wallet_balance DESC, id ASC
		 LIMIT 300`,
	)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر جلب محافظ المشتركين")
	}
	defer rows.Close()

	wallets := make([]fiber.Map, 0)
	for rows.Next() {
		var (
			id    int64
			name  string
			shop  string
			phone string
			email string
			bal   int64
		)
		if err := rows.Scan(&id, &name, &shop, &phone, &email, &bal); err == nil {
			wallets = append(wallets, fiber.Map{
				"user_id":        id,
				"full_name":      name,
				"shop_name":      shop,
				"phone":          phone,
				"email":          email,
				"wallet_balance": bal,
			})
		}
	}
	return middleware.OK(c, fiber.Map{"wallets": wallets})
}

func (h *Handler) AdjustWallet(c *fiber.Ctx) error {
	userID, err := strconv.ParseInt(c.Params("user_id"), 10, 64)
	if err != nil || userID <= 0 {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_user_id", "معرف المشترك غير صالح")
	}
	var req struct {
		Direction string `json:"direction"` // credit | debit
		Amount    int64  `json:"amount"`
		Note      string `json:"note"`
		ClientID  string `json:"client_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الطلب غير صالحة")
	}
	if req.Amount <= 0 {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_amount", "المبلغ يجب أن يكون أكبر من صفر")
	}
	dir := strings.ToLower(strings.TrimSpace(req.Direction))
	if dir != "credit" && dir != "debit" {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_direction", "الاتجاه يجب أن يكون credit أو debit")
	}
	cid := uuid.New()
	if strings.TrimSpace(req.ClientID) != "" {
		if parsed, pErr := uuid.Parse(strings.TrimSpace(req.ClientID)); pErr == nil {
			cid = parsed
		}
	}
	note := strings.TrimSpace(req.Note)
	if note == "" {
		if dir == "credit" {
			note = "شحن يدوي من لوحة الإدارة"
		} else {
			note = "خصم يدوي من لوحة الإدارة"
		}
	}

	tx, err := h.Pool.Begin(c.Context())
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر بدء المعاملة")
	}
	defer tx.Rollback(c.Context())

	var before int64
	err = tx.QueryRow(c.Context(),
		`SELECT wallet_balance FROM users WHERE id = $1 AND deleted_at IS NULL AND role != 'system' FOR UPDATE`,
		userID,
	).Scan(&before)
	if errors.Is(err, pgx.ErrNoRows) {
		return middleware.Fail(c, fiber.StatusNotFound, "user_not_found", "المشترك غير موجود")
	}
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر قفل رصيد المحفظة")
	}

	after := before + req.Amount
	txType := "credit"
	if dir == "debit" {
		if before < req.Amount {
			return middleware.Fail(c, fiber.StatusBadRequest, "insufficient_balance", "رصيد المحفظة غير كافٍ للخصم")
		}
		after = before - req.Amount
		txType = "debit"
	}

	if _, err := tx.Exec(c.Context(),
		`UPDATE users SET wallet_balance = $1, updated_at = NOW() WHERE id = $2`,
		after, userID,
	); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تحديث رصيد المحفظة")
	}
	if _, err := tx.Exec(c.Context(),
		`INSERT INTO wallet_transactions (client_id, user_id, tx_type, amount, balance_before, balance_after, ref_type, ref_id, note)
		 VALUES ($1, $2, $3, $4, $5, $6, 'admin_adjustment', $7, $8)
		 ON CONFLICT (user_id, client_id) DO NOTHING`,
		cid, userID, txType, req.Amount, before, after, strconv.FormatInt(middleware.UserID(c), 10), note,
	); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تسجيل حركة المحفظة")
	}
	if err := tx.Commit(c.Context()); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حفظ تعديل المحفظة")
	}
	return middleware.OK(c, fiber.Map{
		"user_id":        userID,
		"balance_before": before,
		"balance_after":  after,
		"direction":      dir,
		"amount":         req.Amount,
	})
}

// ============================================================================
// TAB 5: البطاقات والخزنة المشفرة
// ============================================================================

func (h *Handler) ListCards(c *fiber.Ctx) error {
	rows, err := h.Pool.Query(c.Context(),
		`SELECT dc.id, dc.client_id::text, dc.provider_key, dc.category, dc.title,
		        dc.cost_amount, dc.sell_amount, dc.is_popular, dc.is_active,
		        COUNT(v.id) AS available_stock
		 FROM digital_cards dc
		 LEFT JOIN vouchers v ON v.card_id = dc.id AND v.status = 'available' AND v.deleted_at IS NULL
		 WHERE dc.deleted_at IS NULL
		 GROUP BY dc.id
		 ORDER BY dc.id ASC`,
	)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر جلب البطاقات")
	}
	defer rows.Close()

	cards := make([]fiber.Map, 0)
	for rows.Next() {
		var (
			id       int64
			cid      string
			provider string
			cat      string
			title    string
			cost     int64
			sell     int64
			popular  bool
			active   bool
			stock    int64
		)
		if err := rows.Scan(&id, &cid, &provider, &cat, &title, &cost, &sell, &popular, &active, &stock); err == nil {
			cards = append(cards, fiber.Map{
				"id":              id,
				"client_id":       cid,
				"provider_key":    provider,
				"category":        cat,
				"title":           title,
				"wholesale_price": cost,
				"retail_price":    sell,
				"is_popular":      popular,
				"is_active":       active,
				"available_stock": stock,
			})
		}
	}
	return middleware.OK(c, fiber.Map{"cards": cards})
}

func (h *Handler) CreateCard(c *fiber.Ctx) error {
	var req struct {
		ProviderKey    string `json:"provider_key"`
		Category       string `json:"category"`
		Title          string `json:"title"`
		WholesalePrice int64  `json:"wholesale_price"`
		RetailPrice    int64  `json:"retail_price"`
		IsPopular      bool   `json:"is_popular"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات البطاقة غير صالحة")
	}
	if strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.Category) == "" {
		return middleware.Fail(c, fiber.StatusBadRequest, "validation_error", "اسم البطاقة والقسم مطلوبان")
	}
	provider := strings.TrimSpace(req.ProviderKey)
	if provider == "" {
		provider = "generic"
	}
	var id int64
	if err := h.Pool.QueryRow(c.Context(),
		`INSERT INTO digital_cards (client_id, provider_key, category, title, cost_amount, sell_amount, is_popular, is_active)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, TRUE)
		 RETURNING id`,
		uuid.New(), provider, strings.TrimSpace(req.Category), strings.TrimSpace(req.Title), req.WholesalePrice, req.RetailPrice, req.IsPopular,
	).Scan(&id); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر إنشاء البطاقة")
	}
	return middleware.Created(c, fiber.Map{"id": id, "title": req.Title})
}

func (h *Handler) SoftDeleteCard(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_id", "معرف البطاقة غير صالح")
	}
	tag, err := h.Pool.Exec(c.Context(),
		`UPDATE digital_cards SET deleted_at = NOW(), is_active = FALSE, updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL`,
		id,
	)
	if err != nil || tag.RowsAffected() == 0 {
		return middleware.Fail(c, fiber.StatusNotFound, "card_not_found", "البطاقة غير موجودة")
	}
	return middleware.OK(c, fiber.Map{"id": id})
}

// UploadVouchers encrypts every voucher PIN using AES-256-GCM before storing in PostgreSQL.
func (h *Handler) UploadVouchers(c *fiber.Ctx) error {
	var req struct {
		CardID   int64 `json:"card_id"`
		Vouchers []struct {
			SerialNumber string `json:"serial_number"`
			Pin          string `json:"pin"`
		} `json:"vouchers"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الطلب غير صالحة")
	}
	if req.CardID <= 0 || len(req.Vouchers) == 0 {
		return middleware.Fail(c, fiber.StatusBadRequest, "validation_error", "يرجى اختيار البطاقة وإدخال رمز واحد على الأقل")
	}

	var cost, sell int64
	if err := h.Pool.QueryRow(c.Context(),
		`SELECT cost_amount, sell_amount FROM digital_cards WHERE id = $1 AND deleted_at IS NULL`,
		req.CardID,
	).Scan(&cost, &sell); err != nil {
		return middleware.Fail(c, fiber.StatusNotFound, "card_not_found", "البطاقة غير موجودة")
	}

	inserted := 0
	for i, v := range req.Vouchers {
		pin := strings.TrimSpace(v.Pin)
		if pin == "" {
			continue
		}
		sn := strings.TrimSpace(v.SerialNumber)
		if sn == "" {
			sn = fmt.Sprintf("SN-%d-%s-%d", req.CardID, randomCodePart(6), i+1)
		}
		enc, err := h.Vault.Encrypt(pin)
		if err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "encrypt_error", "تعذر تشفير رمز البطاقة")
		}
		if _, err := h.Pool.Exec(c.Context(),
			`INSERT INTO vouchers (client_id, card_id, serial_number, pin_encrypted, cost_amount, sell_amount, status)
			 VALUES ($1, $2, $3, $4, $5, $6, 'available')`,
			uuid.New(), req.CardID, sn, enc, cost, sell,
		); err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حفظ الرمز المشفر في الخزنة")
		}
		inserted++
	}
	return middleware.Created(c, fiber.Map{"inserted": inserted, "card_id": req.CardID})
}

// ============================================================================
// TAB 6: الدعم والتنبيهات
// ============================================================================

func (h *Handler) ListTickets(c *fiber.Ctx) error {
	rows, err := h.Pool.Query(c.Context(),
		`SELECT t.id, t.user_id, u.full_name, u.shop_name, t.subject, t.message, t.status, t.reply, t.replied_at, t.created_at
		 FROM tickets t
		 JOIN users u ON u.id = t.user_id
		 WHERE t.deleted_at IS NULL
		 ORDER BY t.created_at DESC
		 LIMIT 200`,
	)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر جلب التذاكر")
	}
	defer rows.Close()
	out := make([]fiber.Map, 0)
	for rows.Next() {
		var (
			id        int64
			uid       int64
			fullName  string
			shopName  string
			subject   string
			message   string
			status    string
			reply     *string
			repliedAt *time.Time
			createdAt time.Time
		)
		if err := rows.Scan(&id, &uid, &fullName, &shopName, &subject, &message, &status, &reply, &repliedAt, &createdAt); err == nil {
			out = append(out, fiber.Map{
				"id":         id,
				"user_id":    uid,
				"full_name":  fullName,
				"shop_name":  shopName,
				"subject":    subject,
				"message":    message,
				"status":     status,
				"reply":      reply,
				"replied_at": repliedAt,
				"created_at": createdAt,
			})
		}
	}
	return middleware.OK(c, fiber.Map{"tickets": out})
}

func (h *Handler) ReplyTicket(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_id", "معرف التذكرة غير صالح")
	}
	var req struct {
		Reply  string `json:"reply"`
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الطلب غير صالحة")
	}
	status := strings.TrimSpace(req.Status)
	if status != "answered" && status != "closed" && status != "open" {
		status = "answered"
	}
	tag, err := h.Pool.Exec(c.Context(),
		`UPDATE tickets SET reply = $1, status = $2, replied_at = NOW(), updated_at = NOW() WHERE id = $3 AND deleted_at IS NULL`,
		strings.TrimSpace(req.Reply), status, id,
	)
	if err != nil || tag.RowsAffected() == 0 {
		return middleware.Fail(c, fiber.StatusNotFound, "ticket_not_found", "التذكرة غير موجودة")
	}
	return middleware.OK(c, fiber.Map{"id": id, "status": status})
}

func (h *Handler) ListAnnouncements(c *fiber.Ctx) error {
	rows, err := h.Pool.Query(c.Context(),
		`SELECT id, title, body, target_audience, is_active, created_at
		 FROM announcements
		 WHERE deleted_at IS NULL
		 ORDER BY created_at DESC
		 LIMIT 100`,
	)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر جلب التنبيهات")
	}
	defer rows.Close()
	out := make([]fiber.Map, 0)
	for rows.Next() {
		var (
			id        int64
			title     string
			body      string
			audience  string
			active    bool
			createdAt time.Time
		)
		if err := rows.Scan(&id, &title, &body, &audience, &active, &createdAt); err == nil {
			out = append(out, fiber.Map{
				"id":              id,
				"title":           title,
				"body":            body,
				"target_audience": audience,
				"is_active":       active,
				"created_at":      createdAt,
			})
		}
	}
	return middleware.OK(c, fiber.Map{"announcements": out})
}

func (h *Handler) CreateAnnouncement(c *fiber.Ctx) error {
	var req struct {
		Title          string `json:"title"`
		Body           string `json:"body"`
		TargetAudience string `json:"target_audience"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الطلب غير صالحة")
	}
	if strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.Body) == "" {
		return middleware.Fail(c, fiber.StatusBadRequest, "validation_error", "عنوان ونص التنبيه مطلوبان")
	}
	audience := strings.TrimSpace(req.TargetAudience)
	if audience == "" {
		audience = "all"
	}
	var id int64
	if err := h.Pool.QueryRow(c.Context(),
		`INSERT INTO announcements (client_id, title, body, target_audience, is_active)
		 VALUES ($1, $2, $3, $4, TRUE) RETURNING id`,
		uuid.New(), strings.TrimSpace(req.Title), strings.TrimSpace(req.Body), audience,
	).Scan(&id); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر نشر التنبيه")
	}
	return middleware.Created(c, fiber.Map{"id": id})
}

func (h *Handler) SoftDeleteAnnouncement(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_id", "معرف التنبيه غير صالح")
	}
	_, _ = h.Pool.Exec(c.Context(),
		`UPDATE announcements SET deleted_at = NOW(), is_active = FALSE, updated_at = NOW() WHERE id = $1`,
		id,
	)
	return middleware.OK(c, fiber.Map{"id": id})
}

// ============================================================================
// FULL REMOTE CONFIG ENGINE (GET /api/v2/config/public & /api/v2/admin/config)
// ============================================================================

type SimBundlePreset struct {
	Name       string `json:"name"`
	Price      int64  `json:"price"`
	Credit     int64  `json:"credit"`
	Cost       int64  `json:"cost"`
	Bonus      int64  `json:"bonus"`
	Commission int64  `json:"commission"`
}

func defaultSimBundles() map[string][]SimBundlePreset {
	return map[string][]SimBundlePreset{
		"zain": {
			{Name: "كفو 15", Price: 16000, Credit: 15000, Cost: 2000, Bonus: 1500, Commission: 1000},
			{Name: "كفو 25", Price: 26000, Credit: 25000, Cost: 2000, Bonus: 1500, Commission: 1500},
			{Name: "كفو 30", Price: 31000, Credit: 30000, Cost: 2000, Bonus: 1500, Commission: 2000},
		},
		"asiacell": {
			{Name: "خط جاهز", Price: 7000, Credit: 1000, Cost: 2500, Bonus: 1000, Commission: 500},
			{Name: "باقة 10", Price: 11000, Credit: 10000, Cost: 2500, Bonus: 1000, Commission: 750},
			{Name: "باقة 20", Price: 21000, Credit: 20000, Cost: 2500, Bonus: 1000, Commission: 1250},
		},
		"korek": {
			{Name: "خط كورك", Price: 6500, Credit: 1000, Cost: 2000, Bonus: 1000, Commission: 500},
			{Name: "باقة 15", Price: 16000, Credit: 15000, Cost: 2000, Bonus: 1000, Commission: 1000},
			{Name: "باقة 25", Price: 26000, Credit: 25000, Cost: 2000, Bonus: 1000, Commission: 1500},
		},
	}
}

func (h *Handler) readConfigMap(c *fiber.Ctx) map[string]string {
	cfg := map[string]string{
		// Carriers (Korek & Asiacell MUST be false/hidden by default)
		"carrier_zain":     "true",
		"carrier_asiacell": "false",
		"carrier_korek":    "false",
		// Modules
		"module_sims":               "true",
		"module_cards":              "true",
		"module_ledger":             "true",
		"module_debts":              "true",
		"module_expenses":           "true",
		"module_printer":            "true",
		"module_barcode_scanner":    "true",
		"module_whatsapp_reminders": "true",
		// Billing
		"billing_zaincash_enabled":         "true",
		"billing_wallet_topup_enabled":     "true",
		"billing_activation_codes_enabled": "true",
		"billing_registration_enabled":     "true",
		"billing_free_trial_days":          "7",
		// App / Maintenance
		"maintenance_mode":         "false",
		"maintenance_message":      "",
		"force_update":             "false",
		"force_update_min_version": "2.0.0",
		"support_whatsapp":         "+9647874500747",
		"announcement_enabled":     "false",
		"announcement_text":        "",
		"download_url":             h.Cfg.AppArm64URL,
		// Debts
		"debts_default_months":         "6",
		"debts_round_installment_step": "250",
		// Legacy aliases
		"feature_cards_enabled":    "true",
		"feature_zaincash_enabled": "true",
	}
	rows, err := h.Pool.Query(c.Context(), `SELECT key, value FROM platform_config`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var k, v string
			if scanErr := rows.Scan(&k, &v); scanErr == nil {
				cfg[k] = v
			}
		}
	}
	return cfg
}

func parseBool(v string) bool {
	return strings.EqualFold(strings.TrimSpace(v), "true")
}

func parseIntDefault(v string, fallback int) int {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return fallback
	}
	return n
}

func (h *Handler) buildStructuredConfig(cfg map[string]string) fiber.Map {
	bundles := defaultSimBundles()
	if raw := strings.TrimSpace(cfg["sim_bundles_json"]); raw != "" {
		var parsed map[string][]SimBundlePreset
		if err := json.Unmarshal([]byte(raw), &parsed); err == nil && len(parsed) > 0 {
			for k, v := range parsed {
				if len(v) > 0 {
					bundles[k] = v
				}
			}
		}
	}

	trialDays := parseIntDefault(cfg["billing_free_trial_days"], 7)
	if trialDays < 0 || trialDays > 365 {
		trialDays = 7
	}
	defMonths := parseIntDefault(cfg["debts_default_months"], 6)
	if defMonths <= 0 || defMonths > 60 {
		defMonths = 6
	}
	roundStep := parseIntDefault(cfg["debts_round_installment_step"], 250)
	if roundStep <= 0 {
		roundStep = 250
	}

	return fiber.Map{
		"carriers": fiber.Map{
			"zain":     parseBool(cfg["carrier_zain"]),
			"asiacell": parseBool(cfg["carrier_asiacell"]),
			"korek":    parseBool(cfg["carrier_korek"]),
		},
		"modules": fiber.Map{
			"sims":               parseBool(cfg["module_sims"]),
			"cards":              parseBool(cfg["module_cards"]) && parseBool(cfg["feature_cards_enabled"]),
			"ledger":             parseBool(cfg["module_ledger"]),
			"debts":              parseBool(cfg["module_debts"]),
			"expenses":           parseBool(cfg["module_expenses"]),
			"printer":            parseBool(cfg["module_printer"]),
			"barcode_scanner":    parseBool(cfg["module_barcode_scanner"]),
			"whatsapp_reminders": parseBool(cfg["module_whatsapp_reminders"]),
		},
		"billing": fiber.Map{
			"zaincash_enabled":         parseBool(cfg["billing_zaincash_enabled"]) && parseBool(cfg["feature_zaincash_enabled"]),
			"wallet_topup_enabled":     parseBool(cfg["billing_wallet_topup_enabled"]),
			"activation_codes_enabled": parseBool(cfg["billing_activation_codes_enabled"]),
			"registration_enabled":     parseBool(cfg["billing_registration_enabled"]),
			"free_trial_days":          trialDays,
		},
		"app": fiber.Map{
			"maintenance_mode":     parseBool(cfg["maintenance_mode"]),
			"maintenance_message":  normalizePlainString(cfg["maintenance_message"]),
			"force_update":         parseBool(cfg["force_update"]),
			"min_version":          normalizePlainString(cfg["force_update_min_version"]),
			"support_whatsapp":     normalizePlainString(cfg["support_whatsapp"]),
			"announcement_enabled": parseBool(cfg["announcement_enabled"]),
			"announcement_text":    normalizePlainString(cfg["announcement_text"]),
			"download_url":         normalizePlainString(cfg["download_url"]),
		},
		"debts": fiber.Map{
			"default_months":         defMonths,
			"round_installment_step": roundStep,
		},
		"sim_bundles": bundles,
	}
}

// PublicConfig handles GET /api/v2/config/public for live remote control in Flutter.
func (h *Handler) PublicConfig(c *fiber.Ctx) error {
	cfg := h.readConfigMap(c)
	return middleware.OK(c, h.buildStructuredConfig(cfg))
}

func (h *Handler) GetConfig(c *fiber.Ctx) error {
	cfg := h.readConfigMap(c)
	out := h.buildStructuredConfig(cfg)
	// Preserve flat legacy keys for backward compatibility.
	out["maintenance_mode"] = parseBool(cfg["maintenance_mode"])
	out["maintenance_message"] = normalizePlainString(cfg["maintenance_message"])
	out["force_update_min_version"] = normalizePlainString(cfg["force_update_min_version"])
	out["feature_cards_enabled"] = parseBool(cfg["module_cards"]) && parseBool(cfg["feature_cards_enabled"])
	out["feature_zaincash_enabled"] = parseBool(cfg["billing_zaincash_enabled"]) && parseBool(cfg["feature_zaincash_enabled"])
	out["download_url"] = normalizePlainString(cfg["download_url"])
	out["r2_configured"] = h.Backups != nil && h.Backups.IsConfigured()
	return middleware.OK(c, out)
}

func (h *Handler) saveConfigKey(c *fiber.Ctx, key, value string) error {
	_, err := h.Pool.Exec(c.Context(),
		`INSERT INTO platform_config (key, value, updated_at)
		 VALUES ($1, $2, NOW())
		 ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()`,
		key, value,
	)
	return err
}

func (h *Handler) UpdateConfig(c *fiber.Ctx) error {
	var body map[string]any
	if err := json.Unmarshal(c.Body(), &body); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الإعدادات غير صالحة")
	}

	saveNested := func(section string, mapping map[string]string) error {
		sub, ok := body[section].(map[string]any)
		if !ok {
			return nil
		}
		for jsonKey, dbKey := range mapping {
			if raw, exists := sub[jsonKey]; exists {
				if err := h.saveConfigKey(c, dbKey, normalizePlainString(raw)); err != nil {
					return err
				}
			}
		}
		return nil
	}

	if err := saveNested("carriers", map[string]string{
		"zain":     "carrier_zain",
		"asiacell": "carrier_asiacell",
		"korek":    "carrier_korek",
	}); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حفظ إعدادات الشركات")
	}

	if err := saveNested("modules", map[string]string{
		"sims":               "module_sims",
		"cards":              "module_cards",
		"ledger":             "module_ledger",
		"debts":              "module_debts",
		"expenses":           "module_expenses",
		"printer":            "module_printer",
		"barcode_scanner":    "module_barcode_scanner",
		"whatsapp_reminders": "module_whatsapp_reminders",
	}); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حفظ إعدادات الوحدات")
	}
	if mods, ok := body["modules"].(map[string]any); ok {
		if raw, exists := mods["cards"]; exists {
			_ = h.saveConfigKey(c, "feature_cards_enabled", normalizePlainString(raw))
		}
	}

	if err := saveNested("billing", map[string]string{
		"zaincash_enabled":         "billing_zaincash_enabled",
		"wallet_topup_enabled":     "billing_wallet_topup_enabled",
		"activation_codes_enabled": "billing_activation_codes_enabled",
		"registration_enabled":     "billing_registration_enabled",
		"free_trial_days":          "billing_free_trial_days",
	}); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حفظ إعدادات الفوترة")
	}
	if bill, ok := body["billing"].(map[string]any); ok {
		if raw, exists := bill["zaincash_enabled"]; exists {
			_ = h.saveConfigKey(c, "feature_zaincash_enabled", normalizePlainString(raw))
		}
	}

	if err := saveNested("app", map[string]string{
		"maintenance_mode":     "maintenance_mode",
		"maintenance_message":  "maintenance_message",
		"force_update":         "force_update",
		"min_version":          "force_update_min_version",
		"support_whatsapp":     "support_whatsapp",
		"announcement_enabled": "announcement_enabled",
		"announcement_text":    "announcement_text",
		"download_url":         "download_url",
	}); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حفظ إعدادات التطبيق")
	}

	if err := saveNested("debts", map[string]string{
		"default_months":         "debts_default_months",
		"round_installment_step": "debts_round_installment_step",
	}); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حفظ إعدادات الأقساط")
	}

	if rawBundles, exists := body["sim_bundles"]; exists && rawBundles != nil {
		if b, err := json.Marshal(rawBundles); err == nil {
			if err := h.saveConfigKey(c, "sim_bundles_json", string(b)); err != nil {
				return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حفظ باقات الخطوط")
			}
		}
	}

	// Support top-level legacy keys cleanly (never storing [object Object]).
	legacy := map[string]string{
		"maintenance_mode":         "maintenance_mode",
		"maintenance_message":      "maintenance_message",
		"force_update_min_version": "force_update_min_version",
		"feature_cards_enabled":    "feature_cards_enabled",
		"feature_zaincash_enabled": "feature_zaincash_enabled",
		"download_url":             "download_url",
	}
	for jsonKey, dbKey := range legacy {
		if raw, exists := body[jsonKey]; exists {
			clean := normalizePlainString(raw)
			if err := h.saveConfigKey(c, dbKey, clean); err != nil {
				return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حفظ الإعدادات")
			}
			if jsonKey == "feature_cards_enabled" {
				_ = h.saveConfigKey(c, "module_cards", clean)
			}
			if jsonKey == "feature_zaincash_enabled" {
				_ = h.saveConfigKey(c, "billing_zaincash_enabled", clean)
			}
		}
	}

	return h.GetConfig(c)
}

func (h *Handler) RunNightlyBackup(c *fiber.Ctx) error {
	if h.Backups == nil || !h.Backups.IsConfigured() {
		return middleware.Fail(c, fiber.StatusServiceUnavailable, "backup_not_configured", "خدمة النسخ الاحتياطي R2 غير مهيأة في متغيرات البيئة")
	}
	res, err := h.Backups.RunNightly(c.Context(), time.Now())
	if err != nil {
		return middleware.Fail(c, fiber.StatusBadGateway, "backup_failed", err.Error())
	}
	return middleware.OK(c, fiber.Map{"backup": res})
}

func (h *Handler) ListR2Backups(c *fiber.Ctx) error {
	if h.Backups == nil || !h.Backups.IsConfigured() {
		return middleware.OK(c, fiber.Map{
			"configured": false,
			"backups":    []any{},
		})
	}
	raw, err := h.Backups.ListRemoteBackups(c.Context())
	if err != nil {
		return middleware.Fail(c, fiber.StatusBadGateway, "backup_list_failed", err.Error())
	}
	return middleware.OK(c, fiber.Map{
		"configured": true,
		"raw":        json.RawMessage(raw),
	})
}
