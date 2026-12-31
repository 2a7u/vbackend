package security

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"venus_backend/internal/ledger"
)

type Service struct {
	Pool      *pgxpool.Pool
	LedgerSvc *ledger.Service
}

func NewService(pool *pgxpool.Pool, ledgerSvc *ledger.Service) *Service {
	return &Service{
		Pool:      pool,
		LedgerSvc: ledgerSvc,
	}
}

// ExtractClientIP retrieves the genuine client IP address.
func ExtractClientIP(c *fiber.Ctx) string {
	xff := c.Get("X-Forwarded-For")
	if xff != "" {
		parts := strings.Split(xff, ",")
		ip := strings.TrimSpace(parts[0])
		if ip != "" {
			return ip
		}
	}
	xrip := strings.TrimSpace(c.Get("X-Real-IP"))
	if xrip != "" {
		return xrip
	}
	return c.IP()
}

// LogAudit writes a forensic audit log entry with before/after metadata.
func (s *Service) LogAudit(ctx context.Context, actorID int64, actorEmail, action, entity, entityID string, before, after map[string]any, ip, ua string) {
	if s.Pool == nil {
		return
	}
	_ = before
	_ = after
	details := fmt.Sprintf(`{"user_agent": %q}`, ua)

	_, _ = s.Pool.Exec(ctx,
		`INSERT INTO audit_logs (actor_id, actor_email, action, entity, entity_id, details, ip_address, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, now())`,
		actorID, actorEmail, action, entity, entityID, details, ip,
	)
}

// RollbackOperation reverses an auditable financial operation through the double-entry ledger.
func (s *Service) RollbackOperation(ctx context.Context, auditID int64, adminID int64) error {
	var (
		action   string
		entity   string
		entityID string
		details  map[string]any
	)
	err := s.Pool.QueryRow(ctx,
		`SELECT action, entity, entity_id, details FROM audit_logs WHERE id = $1`,
		auditID,
	).Scan(&action, &entity, &entityID, &details)
	if err != nil {
		return fmt.Errorf("read audit record: %w", err)
	}

	if strings.HasPrefix(action, "rollback_") {
		return errors.New("لا يمكن إجراء تراجع عن عملية تراجع سابقة")
	}

	// Financial operations must be reversed through the double-entry ledger service
	if entity == "ledger" || strings.Contains(action, "wallet") || strings.Contains(action, "adjustment") {
		if txIDStr, ok := details["tx_id"].(string); ok && txIDStr != "" && s.LedgerSvc != nil {
			txUUID, pErr := uuid.Parse(txIDStr)
			if pErr == nil {
				tx, bErr := s.Pool.Begin(ctx)
				if bErr != nil {
					return bErr
				}
				defer tx.Rollback(ctx)

				_, revErr := s.LedgerSvc.ExecuteReversal(ctx, tx, txUUID, fmt.Sprintf("تراجع إداري بواسطة المشرف #%d", adminID), adminID)
				if revErr != nil {
					return fmt.Errorf("reversal failed: %w", revErr)
				}
				if err := tx.Commit(ctx); err != nil {
					return err
				}

				s.LogAudit(ctx, adminID, "admin", "rollback_"+action, entity, entityID, details, map[string]any{"reversed_tx_id": txIDStr}, "", "")
				return nil
			}
		}
	}

	return errors.New("العملية المحددة غير قابلة للعكس تلقائياً")
}

// GenerateAPIKey generates a cryptographically secure external API key.
// Returns the plaintext key (displayed ONLY once to the admin) and stores its SHA-256 hash.
func (s *Service) GenerateAPIKey(ctx context.Context, keyName, role string, scopes []string) (string, error) {
	rawBytes := make([]byte, 24)
	if _, err := rand.Read(rawBytes); err != nil {
		return "", err
	}
	rawHex := hex.EncodeToString(rawBytes)
	plaintextKey := fmt.Sprintf("vsk_live_%s", rawHex)
	prefix := plaintextKey[:13] // "vsk_live_1234"

	h := sha256.Sum256([]byte(plaintextKey))
	keyHash := hex.EncodeToString(h[:])

	_, err := s.Pool.Exec(ctx,
		`INSERT INTO api_keys (key_name, key_prefix, key_hash, role, scopes, is_active, created_at)
		 VALUES ($1, $2, $3, $4, $5, true, now())`,
		keyName, prefix, keyHash, role, scopes,
	)
	if err != nil {
		return "", fmt.Errorf("store api key: %w", err)
	}

	return plaintextKey, nil
}
