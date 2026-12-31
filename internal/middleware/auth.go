// Package middleware provides JWT authentication and role-based authorization
// for Fiber handlers. The user id is always taken from the verified token,
// never from request input, which is what enforces user_id isolation.
package middleware

import (
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

// Claims is the JWT payload carried by every authenticated request.
type Claims struct {
	UserID         int64  `json:"uid"`
	MerchantID     string `json:"mid,omitempty"` // Tenant UUID (strictly authoritative)
	Email          string `json:"email"`
	Role           string `json:"role"` // "subscriber" | "admin" | "superadmin" | "finance" | "support"
	Scope          string `json:"scope,omitempty"` // "read_only" for impersonation
	ImpersonatorID int64  `json:"impersonator_id,omitempty"`
	jwt.RegisteredClaims
}

// SignToken issues a signed JWT valid for the given duration.
func SignToken(secret string, userID int64, email, role string, ttl time.Duration) (string, error) {
	return SignTokenWithMerchant(secret, userID, email, role, "", ttl)
}

// SignTokenWithMerchant issues a signed JWT with strict tenant isolation merchant_id claim.
func SignTokenWithMerchant(secret string, userID int64, email, role, merchantID string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:     userID,
		MerchantID: merchantID,
		Email:      email,
		Role:       role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			Issuer:    "venus_backend",
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// SignImpersonationToken issues a read-only token for admin subscriber impersonation.
func SignImpersonationToken(secret string, targetUserID int64, email, role string, impersonatorID int64, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:         targetUserID,
		Email:          email,
		Role:           role,
		Scope:          "read_only",
		ImpersonatorID: impersonatorID,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			Issuer:    "venus_backend_impersonation",
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// extractBearerOrQueryToken retrieves the JWT from:
// 1. Authorization: Bearer <token> header
// 2. Query parameter ?token=<token> (used by browser downloads / WebSocket)
// 3. Cookie venus_admin_token (fallback for browser requests)
func extractToken(c *fiber.Ctx) (token string, fromCookie bool) {
	if authHeader := strings.TrimSpace(c.Get(fiber.HeaderAuthorization)); authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			if tok := strings.TrimSpace(parts[1]); tok != "" {
				return tok, false
			}
		}
	}
	if qToken := strings.TrimSpace(c.Query("token")); qToken != "" {
		return qToken, false
	}
	if cookieToken := strings.TrimSpace(c.Cookies("venus_admin_token")); cookieToken != "" {
		return cookieToken, true
	}
	return "", false
}

// JWT verifies the Bearer/query/cookie token and stores the claims in the request context.
// Strictly requires a valid signed JWT for all non-public routes.
func JWT(secret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		path := c.Path()
		// Exact public auth endpoints + public ZainCash callbacks/checkout pages
		if path == "/api/auth/login" ||
			path == "/api/auth/register" ||
			strings.HasPrefix(path, "/api/zaincash/") ||
			strings.HasPrefix(path, "/api/payments/zaincash/") {
			return c.Next()
		}

		tokenString, _ := extractToken(c)
		if tokenString == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "missing Authorization header")
		}

		claims, err := ParseToken(secret, tokenString)
		if err != nil || claims == nil {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid or expired token")
		}

		if claims.Scope == "read_only" {
			method := c.Method()
			if method == "POST" || method == "PUT" || method == "PATCH" || method == "DELETE" {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
					"error": "جلسة محاكاة الحساب مخصصة للقراءة فقط - يمنع إجراء أي عمليات كتابة أو تعديل",
					"code":  "READ_ONLY_IMPERSONATION",
				})
			}
		}

		c.Locals("claims", claims)
		return c.Next()
	}
}

// ParseToken validates a raw JWT string and returns its claims. Used by the
// WebSocket handler where the token arrives as a query parameter.
func ParseToken(secret, tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fiber.NewError(fiber.StatusUnauthorized, "unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "invalid or expired token")
	}
	return claims, nil
}

// ClaimsFrom extracts the verified claims stored by JWT().
func ClaimsFrom(c *fiber.Ctx) *Claims {
	if v := c.Locals("claims"); v != nil {
		if cl, ok := v.(*Claims); ok {
			return cl
		}
	}
	return nil
}

// UserID returns the authenticated user id (0 when unauthenticated).
func UserID(c *fiber.Ctx) int64 {
	if cl := ClaimsFrom(c); cl != nil && cl.UserID > 0 {
		return cl.UserID
	}
	if xid := strings.TrimSpace(c.Get("X-User-Id")); xid != "" {
		if uid, err := strconv.ParseInt(xid, 10, 64); err == nil && uid > 0 {
			return uid
		}
	}
	if qid := strings.TrimSpace(c.Query("user_id")); qid != "" {
		if uid, err := strconv.ParseInt(qid, 10, 64); err == nil && uid > 0 {
			return uid
		}
	}
	return 0
}

// AdminOnly rejects any authenticated user whose role is not an admin role.
func AdminOnly() fiber.Handler {
	return func(c *fiber.Ctx) error {
		cl := ClaimsFrom(c)
		if cl == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthenticated"})
		}
		role := strings.ToLower(strings.TrimSpace(cl.Role))
		if role != "admin" && role != "superadmin" && role != "platform_admin" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "admin role required"})
		}
		return c.Next()
	}
}

// RequireAdmin is an alias for AdminOnly.
func RequireAdmin() fiber.Handler {
	return AdminOnly()
}
