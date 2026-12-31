package auth

import (
	"errors"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"venus_backend/internal/middleware"
)

var iraqMobileRe = regexp.MustCompile(`^\+9647[0-9]{9}$`)

// Handler serves /api/v2/auth endpoints.
type Handler struct {
	Pool      *pgxpool.Pool
	JWTSecret string
	JWTTTL    time.Duration
}

// UserDTO is the safe public representation of a user (never exposes password_hash).
type UserDTO struct {
	ID                    int64      `json:"id"`
	FullName              string     `json:"full_name"`
	ShopName              string     `json:"shop_name"`
	Phone                 string     `json:"phone"`
	Email                 string     `json:"email"`
	Role                  string     `json:"role"`
	WalletBalance         int64      `json:"wallet_balance"`
	PlanKey               string     `json:"plan_key"`
	SubscriptionExpiresAt *time.Time `json:"subscription_expires_at,omitempty"`
	DeviceLocked          bool       `json:"device_locked"`
	IsActive              bool       `json:"is_active"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

// NormalizeIraqPhone normalizes common Iraqi mobile formats into +9647XXXXXXXXX.
func NormalizeIraqPhone(raw string) (string, bool) {
	cleaned := strings.TrimSpace(raw)
	replacer := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "")
	cleaned = replacer.Replace(cleaned)

	switch {
	case strings.HasPrefix(cleaned, "00964"):
		cleaned = "+" + cleaned[2:]
	case strings.HasPrefix(cleaned, "964") && !strings.HasPrefix(cleaned, "+"):
		cleaned = "+" + cleaned
	case strings.HasPrefix(cleaned, "07") && len(cleaned) == 11:
		cleaned = "+964" + cleaned[1:]
	case strings.HasPrefix(cleaned, "7") && len(cleaned) == 10:
		cleaned = "+964" + cleaned
	}

	if !iraqMobileRe.MatchString(cleaned) {
		return "", false
	}
	return cleaned, true
}

func normalizeEmail(raw string) (string, bool) {
	e := strings.ToLower(strings.TrimSpace(raw))
	if e == "" {
		return "", false
	}
	addr, err := mail.ParseAddress(e)
	if err != nil || strings.ToLower(addr.Address) != e {
		return "", false
	}
	return e, true
}

// Register handles POST /api/v2/auth/register.
func (h *Handler) Register(c *fiber.Ctx) error {
	var req struct {
		FullName string `json:"full_name"`
		ShopName string `json:"shop_name"`
		Phone    string `json:"phone"`
		Email    string `json:"email"`
		Password string `json:"password"`
		DeviceID string `json:"device_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الطلب غير صالحة")
	}

	fullName := strings.TrimSpace(req.FullName)
	shopName := strings.TrimSpace(req.ShopName)
	if fullName == "" || shopName == "" {
		return middleware.Fail(c, fiber.StatusBadRequest, "validation_error", "الاسم الكامل واسم المتجر مطلوبان")
	}
	phone, ok := NormalizeIraqPhone(req.Phone)
	if !ok {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_phone", "يرجى إدخال رقم هاتف عراقي صحيح (مثال: 07701234567)")
	}
	email, ok := normalizeEmail(req.Email)
	if !ok {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_email", "يرجى إدخال بريد إلكتروني صحيح")
	}
	if len(req.Password) < 6 {
		return middleware.Fail(c, fiber.StatusBadRequest, "weak_password", "كلمة المرور يجب أن لا تقل عن 6 أحرف")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "hash_error", "تعذر تأمين كلمة المرور")
	}

	var deviceID *string
	if d := strings.TrimSpace(req.DeviceID); d != "" {
		deviceID = &d
	}

	var u UserDTO
	err = h.Pool.QueryRow(c.Context(),
		`INSERT INTO users (full_name, shop_name, phone, email, password_hash, role, device_id, plan_key, subscription_expires_at)
		 VALUES ($1, $2, $3, $4, $5, 'subscriber', $6, 'trial', NOW() + INTERVAL '7 days')
		 RETURNING id, full_name, shop_name, phone, email, role, wallet_balance, plan_key,
		           subscription_expires_at, device_locked, is_active, created_at, updated_at`,
		fullName, shopName, phone, email, string(hash), deviceID,
	).Scan(
		&u.ID, &u.FullName, &u.ShopName, &u.Phone, &u.Email, &u.Role,
		&u.WalletBalance, &u.PlanKey, &u.SubscriptionExpiresAt,
		&u.DeviceLocked, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return middleware.Fail(c, fiber.StatusConflict, "duplicate_account", "البريد الإلكتروني أو رقم الهاتف مسجل مسبقاً")
		}
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر إنشاء الحساب")
	}

	token, err := middleware.GenerateToken(h.JWTSecret, h.JWTTTL, u.ID, u.Role)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "token_error", "تعذر إنشاء جلسة الدخول")
	}

	return middleware.Created(c, fiber.Map{
		"token": token,
		"user":  u,
	})
}

// Login handles POST /api/v2/auth/login.
// Accepts email, phone, or identifier plus password.
func (h *Handler) Login(c *fiber.Ctx) error {
	var req struct {
		Identifier string `json:"identifier"`
		Email      string `json:"email"`
		Phone      string `json:"phone"`
		Password   string `json:"password"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الطلب غير صالحة")
	}

	rawID := strings.TrimSpace(req.Identifier)
	if rawID == "" {
		rawID = strings.TrimSpace(req.Email)
	}
	if rawID == "" {
		rawID = strings.TrimSpace(req.Phone)
	}
	if rawID == "" || req.Password == "" {
		return middleware.Fail(c, fiber.StatusBadRequest, "validation_error", "يرجى إدخال البريد الإلكتروني أو رقم الهاتف وكلمة المرور")
	}

	var query string
	var arg string
	if strings.Contains(rawID, "@") {
		email, ok := normalizeEmail(rawID)
		if !ok {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_email", "صيغة البريد الإلكتروني غير صحيحة")
		}
		query = `SELECT id, full_name, shop_name, phone, email, password_hash, role, wallet_balance, plan_key,
		                subscription_expires_at, device_locked, is_active, created_at, updated_at
		         FROM users WHERE email = $1 AND deleted_at IS NULL`
		arg = email
	} else {
		phone, ok := NormalizeIraqPhone(rawID)
		if !ok {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_phone", "صيغة رقم الهاتف غير صحيحة")
		}
		query = `SELECT id, full_name, shop_name, phone, email, password_hash, role, wallet_balance, plan_key,
		                subscription_expires_at, device_locked, is_active, created_at, updated_at
		         FROM users WHERE phone = $1 AND deleted_at IS NULL`
		arg = phone
	}

	var u UserDTO
	var pwHash string
	err := h.Pool.QueryRow(c.Context(), query, arg).Scan(
		&u.ID, &u.FullName, &u.ShopName, &u.Phone, &u.Email, &pwHash, &u.Role,
		&u.WalletBalance, &u.PlanKey, &u.SubscriptionExpiresAt,
		&u.DeviceLocked, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return middleware.Fail(c, fiber.StatusUnauthorized, "invalid_credentials", "بيانات الدخول غير صحيحة")
	}
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر التحقق من الحساب")
	}
	if !u.IsActive {
		return middleware.Fail(c, fiber.StatusForbidden, "account_disabled", "هذا الحساب موقوف، يرجى التواصل مع الدعم")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(pwHash), []byte(req.Password)); err != nil {
		return middleware.Fail(c, fiber.StatusUnauthorized, "invalid_credentials", "بيانات الدخول غير صحيحة")
	}

	token, err := middleware.GenerateToken(h.JWTSecret, h.JWTTTL, u.ID, u.Role)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "token_error", "تعذر إنشاء جلسة الدخول")
	}

	return middleware.OK(c, fiber.Map{
		"token": token,
		"user":  u,
	})
}

// Me handles GET /api/v2/auth/me.
func (h *Handler) Me(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	var u UserDTO
	err := h.Pool.QueryRow(c.Context(),
		`SELECT id, full_name, shop_name, phone, email, role, wallet_balance, plan_key,
		        subscription_expires_at, device_locked, is_active, created_at, updated_at
		 FROM users WHERE id = $1 AND deleted_at IS NULL`,
		uid,
	).Scan(
		&u.ID, &u.FullName, &u.ShopName, &u.Phone, &u.Email, &u.Role,
		&u.WalletBalance, &u.PlanKey, &u.SubscriptionExpiresAt,
		&u.DeviceLocked, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return middleware.Fail(c, fiber.StatusNotFound, "user_not_found", "المستخدم غير موجود")
	}
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر جلب بيانات المستخدم")
	}
	return middleware.OK(c, fiber.Map{"user": u})
}
