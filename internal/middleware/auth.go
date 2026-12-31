package middleware

import (
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

const (
	localUserIDKey = "v2_uid"
	localRoleKey   = "v2_role"
)

// Claims contains the minimal JWT payload for VENUS POS v2-clean.
type Claims struct {
	UID  int64  `json:"uid"`
	Role string `json:"role"`
	jwt.RegisteredClaims
}

// GenerateToken signs a HS256 JWT carrying uid, role, iat, and exp.
func GenerateToken(secret string, ttl time.Duration, uid int64, role string) (string, error) {
	now := time.Now().UTC()
	claims := Claims{
		UID:  uid,
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ParseToken verifies signature and expiry and extracts Claims.
func ParseToken(secret, tokenString string) (*Claims, error) {
	claims := &Claims{}
	parsed, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil || !parsed.Valid || claims.UID <= 0 {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil
}

// RequireAuth validates the Bearer token and stores uid/role in Fiber locals.
func RequireAuth(secret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := strings.TrimSpace(c.Get(fiber.HeaderAuthorization))
		if header == "" {
			return Fail(c, fiber.StatusUnauthorized, "unauthorized", "يرجى تسجيل الدخول أولاً")
		}
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			return Fail(c, fiber.StatusUnauthorized, "invalid_auth_header", "صيغة رمز الدخول غير صالحة")
		}
		claims, err := ParseToken(secret, strings.TrimSpace(parts[1]))
		if err != nil {
			return Fail(c, fiber.StatusUnauthorized, "invalid_token", "انتهت صلاحية الجلسة، يرجى تسجيل الدخول مجدداً")
		}
		c.Locals(localUserIDKey, claims.UID)
		c.Locals(localRoleKey, claims.Role)
		return c.Next()
	}
}

// UserID extracts the authenticated user's BIGINT ID from Fiber locals.
func UserID(c *fiber.Ctx) int64 {
	if v, ok := c.Locals(localUserIDKey).(int64); ok {
		return v
	}
	return 0
}

// Role extracts the authenticated user's role from Fiber locals.
func Role(c *fiber.Ctx) string {
	if v, ok := c.Locals(localRoleKey).(string); ok {
		return v
	}
	return ""
}
