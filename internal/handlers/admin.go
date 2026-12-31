// Package handlers: admin superpower endpoints — one-time factory reset,
// full audit log, subscriber management (edit/delete), and digital cards.
package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"venus_backend/internal/fraud"
	"venus_backend/internal/ledger"
	"venus_backend/internal/middleware"
)

// AdminHandler groups all admin-only endpoints.
type AdminHandler struct {
	Pool        *pgxpool.Pool
	Hub         *WSHub
	LedgerSvc   *ledger.Service
	FraudEngine *fraud.Engine
}

// audit writes one row into audit_logs. Never fails the request.
func (h *AdminHandler) audit(c *fiber.Ctx, action, entity, entityID string, details map[string]any) {
	if h == nil || h.Pool == nil {
		return
	}
	cl := middleware.ClaimsFrom(c)
	uid := int64(0)
	email, name, store := "", "", ""
	if cl != nil {
		uid = cl.UserID
		email = cl.Email
	}
	if uid > 0 {
		_ = h.Pool.QueryRow(c.Context(),
			`SELECT email, full_name, store_name FROM users WHERE id = $1`, uid,
		).Scan(&email, &name, &store)
	}
	ip := c.IP()
	_, _ = h.Pool.Exec(c.Context(),
		`INSERT INTO audit_logs (user_id, user_email, user_name, store_name, action, entity, entity_id, details, ip_address)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb, $9)`,
		nullableInt64(uid), email, name, store, action, entity, entityID, toJSON(details), ip)
}

// auditTx is the transactional variant used inside handlers that already hold a tx.
func auditTx(ctx context.Context, tx pgx.Tx, uid int64, email, action, entity, entityID string, details map[string]any, ip string) {
	name, store := "", ""
	_ = tx.QueryRow(ctx, `SELECT full_name, store_name FROM users WHERE id = $1`, uid).Scan(&name, &store)
	_, _ = tx.Exec(ctx,
		`INSERT INTO audit_logs (user_id, user_email, user_name, store_name, action, entity, entity_id, details, ip_address)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb, $9)`,
		nullableInt64(uid), email, name, store, action, entity, entityID, toJSON(details), ip)
}

func nullableInt64(v int64) any {
	if v <= 0 {
		return nil
	}
	return v
}

func toJSON(m map[string]any) string {
	if m == nil {
		return "{}"
	}
	// minimal JSON encoding without pulling encoding/json into hot path twice
	b, err := json.Marshal(m)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// ---------------------------------------------------------------------------
// R1: Safe Factory Data Reset Engine (Zero-State Production Wipe)
// ---------------------------------------------------------------------------

// FactoryResetDatabase executes an atomic zero-state production wipe inside a single
// PostgreSQL transaction: disables append-only triggers on ledger tables, truncates
// all transactional/test tables, deletes non-admin subscribers, resets the Super Admin
// balance to 0 IQD, resets sequences, and re-seeds default subscription plans.
func FactoryResetDatabase(ctx context.Context, pool *pgxpool.Pool) error {
	if pool == nil {
		return fmt.Errorf("database pool is nil")
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	wipeBlocks := `
	DO $$
	DECLARE
		t TEXT;
		tables_to_wipe TEXT[] := ARRAY[
			'wallet_ledger', 'ledger_entries', 'zaincash_transactions',
			'activation_codes', 'vouchers_vault', 'digital_card_vouchers',
			'digital_cards', 'audit_logs', 'fraud_events', 'fraud_alerts',
			'integrity_alerts', 'sim_sales', 'credit_sales', 'sim_inventory',
			'debt_payments', 'debt_contracts', 'store_expenses',
			'support_tickets', 'subscriber_backups', 'subscriptions',
			'login_history', 'reconciliation_reports', 'financial_closes',
			'idempotency_keys', 'idem_keys', 'tills_shifts', 'sync_tombstones',
			'limits_blocks', 'bulk_actions_log', 'subscriber_price_overrides'
		];
	BEGIN
		IF EXISTS (SELECT 1 FROM pg_tables WHERE schemaname = 'public' AND tablename = 'wallet_ledger') THEN
			EXECUTE 'ALTER TABLE wallet_ledger DISABLE TRIGGER ALL';
		END IF;
		IF EXISTS (SELECT 1 FROM pg_tables WHERE schemaname = 'public' AND tablename = 'ledger_entries') THEN
			EXECUTE 'ALTER TABLE ledger_entries DISABLE TRIGGER ALL';
		END IF;

		FOREACH t IN ARRAY tables_to_wipe LOOP
			IF EXISTS (SELECT 1 FROM pg_tables WHERE schemaname = 'public' AND tablename = t) THEN
				EXECUTE format('TRUNCATE TABLE %I RESTART IDENTITY CASCADE', t);
			END IF;
		END LOOP;

		IF EXISTS (SELECT 1 FROM pg_tables WHERE schemaname = 'public' AND tablename = 'wallet_ledger') THEN
			EXECUTE 'ALTER TABLE wallet_ledger ENABLE TRIGGER ALL';
		END IF;
		IF EXISTS (SELECT 1 FROM pg_tables WHERE schemaname = 'public' AND tablename = 'ledger_entries') THEN
			EXECUTE 'ALTER TABLE ledger_entries ENABLE TRIGGER ALL';
		END IF;
	END $$;`

	if _, err := tx.Exec(ctx, wipeBlocks); err != nil {
		return fmt.Errorf("truncate tables: %w", err)
	}

	adminEmail := strings.ToLower(strings.TrimSpace(superAdminEmail()))

	// Delete all test subscribers while preserving the Super Admin and internal system ledger accounts
	if _, err := tx.Exec(ctx,
		`DELETE FROM users WHERE role != 'admin' AND role != 'system' AND LOWER(email) != $1`,
		adminEmail,
	); err != nil {
		return fmt.Errorf("delete subscribers: %w", err)
	}

	// Reset Super Admin account balance and ensure active admin status
	if _, err := tx.Exec(ctx,
		`UPDATE users
		 SET wallet_balance = 0,
		     role = 'admin',
		     is_approved = TRUE,
		     status = 'active',
		     wallet_status = 'active'
		 WHERE LOWER(email) = $1 OR role = 'admin'`,
		adminEmail,
	); err != nil {
		return fmt.Errorf("reset super admin: %w", err)
	}

	// Reset system ledger accounts balance to 0
	_, _ = tx.Exec(ctx, `UPDATE users SET wallet_balance = 0 WHERE role = 'system'`)

	// Reset users ID sequence so the next new subscriber starts cleanly
	_, _ = tx.Exec(ctx,
		`SELECT setval(pg_get_serial_sequence('users', 'id'), GREATEST(COALESCE((SELECT MAX(id) FROM users), 1), 1), true)`,
	)

	// Re-seed default subscription_plans
	if _, err := tx.Exec(ctx, `
		INSERT INTO subscription_plans (plan_key, title, original_price_iqd, price_iqd, discount_percent, duration_days, badge_text)
		VALUES
		  ('super_economy', 'سوبر اقتصادي', 15000, 15000, 0, 30, 'الأوفر'),
		  ('plus', 'بلص', 55000, 55000, 0, 180, 'الأكثر شعبية'),
		  ('business', 'أعمال', 125000, 125000, 0, 365, 'أفضل قيمة')
		ON CONFLICT (plan_key) DO UPDATE SET
		  title = EXCLUDED.title,
		  original_price_iqd = EXCLUDED.original_price_iqd,
		  price_iqd = EXCLUDED.price_iqd,
		  discount_percent = EXCLUDED.discount_percent,
		  duration_days = EXCLUDED.duration_days,
		  badge_text = EXCLUDED.badge_text,
		  updated_at = now()
	`); err != nil {
		return fmt.Errorf("re-seed subscription_plans: %w", err)
	}

	// Re-seed default system_settings
	_, _ = tx.Exec(ctx, `
		INSERT INTO system_settings (key, value) VALUES ('vault_required_key_version', '1')
		ON CONFLICT (key) DO NOTHING
	`)

	return tx.Commit(ctx)
}

// RunOneTimeResets executes the one-time zero-state production wipe on deploy
// if 'clean_production_reset_2026_v3' has not yet been recorded in system_meta.
func (h *AdminHandler) RunOneTimeResets(ctx context.Context) error {
	if h == nil || h.Pool == nil {
		return nil
	}
	const resetKey = "clean_production_reset_2026_v3"
	var exists bool
	err := h.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM system_meta WHERE key = $1)`, resetKey).Scan(&exists)
	if err != nil {
		return err
	}
	if exists {
		return nil // already ran once — never wipe again on subsequent server restarts
	}
	if err := FactoryResetDatabase(ctx, h.Pool); err != nil {
		return err
	}
	_, err = h.Pool.Exec(ctx,
		`INSERT INTO system_meta (key) VALUES ($1) ON CONFLICT (key) DO NOTHING`,
		resetKey,
	)
	return err
}

// FactoryReset is the admin endpoint that triggers an immediate zero-state factory reset.
// POST /api/admin/factory-reset & POST /api/admin/system/factory-reset
func (h *AdminHandler) FactoryReset(c *fiber.Ctx) error {
	if err := FactoryResetDatabase(c.Context(), h.Pool); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "فشل إعادة ضبط المصنع: " + err.Error()})
	}
	h.audit(c, "FACTORY_RESET", "system", "clean_production_reset_2026_v3", map[string]any{"at": time.Now()})
	return c.JSON(fiber.Map{
		"success": true,
		"reset":   "clean_production_reset_2026_v3",
		"message": "تمت إعادة ضبط المصنع وتصفير جميع البيانات بنجاح",
	})
}

// ---------------------------------------------------------------------------
// R4: Audit log listing (admin) — real-time oversight of all actions/deletions
// ---------------------------------------------------------------------------

// ListAuditLogs (admin) returns the latest audit entries.
// GET /api/admin/audit-logs?limit=200
func (h *AdminHandler) ListAuditLogs(c *fiber.Ctx) error {
	limit := 200
	if v := c.QueryInt("limit", 200); v > 0 && v <= 1000 {
		limit = v
	}
	rows, err := h.Pool.Query(c.Context(),
		`SELECT id, user_id, user_email, user_name, store_name, action, entity, entity_id, details, ip_address, created_at
		 FROM audit_logs ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
	}
	defer rows.Close()
	out := make([]fiber.Map, 0)
	for rows.Next() {
		var (
			id        int64
			uid       *int64
			email     string
			name      string
			store     string
			action    string
			entity    string
			entityID  string
			details   []byte
			ip        string
			createdAt time.Time
		)
		if err := rows.Scan(&id, &uid, &email, &name, &store, &action, &entity, &entityID, &details, &ip, &createdAt); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "scan error"})
		}
		out = append(out, fiber.Map{
			"id": id, "user_id": uid, "user_email": email, "user_name": name,
			"store_name": store, "action": action, "entity": entity, "entity_id": entityID,
			"details": string(details), "ip_address": ip, "created_at": createdAt,
		})
	}
	return c.JSON(out)
}

// ListLoginHistory (admin) returns login history for a user or everyone.
// GET /api/admin/login-history?user_id=123
func (h *AdminHandler) ListLoginHistory(c *fiber.Ctx) error {
	query := `SELECT id, user_id, email, success, ip_address, created_at FROM login_history ORDER BY created_at DESC LIMIT 500`
	args := []any{}
	if uid := c.QueryInt("user_id", 0); uid > 0 {
		query = `SELECT id, user_id, email, success, ip_address, created_at FROM login_history WHERE user_id = $1 ORDER BY created_at DESC LIMIT 500`
		args = append(args, uid)
	}
	rows, err := h.Pool.Query(c.Context(), query, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
	}
	defer rows.Close()
	out := make([]fiber.Map, 0)
	for rows.Next() {
		var (
			id        int64
			uid       int64
			email     string
			success   bool
			ip        string
			createdAt time.Time
		)
		if err := rows.Scan(&id, &uid, &email, &success, &ip, &createdAt); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "scan error"})
		}
		out = append(out, fiber.Map{
			"id": id, "user_id": uid, "email": email, "success": success,
			"ip_address": ip, "created_at": createdAt,
		})
	}
	return c.JSON(out)
}

// ---------------------------------------------------------------------------
// R5A: Subscriber management — full edit (incl. avatar/address) + delete
// ---------------------------------------------------------------------------

type adminUpdateUserRequest struct {
	Email              *string  `json:"email"`
	Password           *string  `json:"password"`
	FullName           *string  `json:"full_name"`
	StoreName          *string  `json:"store_name"`
	Phone              *string  `json:"phone"`
	Address            *string  `json:"address"`
	AvatarURL          *string  `json:"avatar_url"`
	Role               *string  `json:"role"`
	Approved           *bool    `json:"is_approved"`
	Status             *string  `json:"status"`
	PlanName           *string  `json:"plan_name"`
	SubscriptionEndsAt *string  `json:"subscription_ends_at"`
	WalletBalance      *float64 `json:"wallet_balance"`
}

// AdminUpdateUser (admin) edits any subscriber field.
// PUT /api/admin/users/:id
func (h *AdminHandler) AdminUpdateUser(c *fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user id"})
	}
	var req adminUpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid JSON body"})
	}

	tx, err := h.Pool.Begin(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
	}
	defer tx.Rollback(c.Context())

	var targetRole, targetEmail string
	if err := tx.QueryRow(c.Context(), `SELECT COALESCE(role, ''), COALESCE(email, '') FROM users WHERE id = $1`, id).Scan(&targetRole, &targetEmail); err != nil {
		if err == pgx.ErrNoRows {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
	}
	if strings.EqualFold(targetRole, "system") || strings.HasSuffix(strings.ToLower(targetEmail), "@venus.internal") {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "لا يمكن تعديل أو حذف حسابات النظام الداخلية"})
	}

	if req.Email != nil {
		e := strings.ToLower(strings.TrimSpace(*req.Email))
		if !validEmail(e) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid email"})
		}
		var other int64
		err = tx.QueryRow(c.Context(), `SELECT id FROM users WHERE email = $1 AND id <> $2`, e, id).Scan(&other)
		if err == nil {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "email already in use"})
		}
		if err != pgx.ErrNoRows {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
		}
		if _, err := tx.Exec(c.Context(), `UPDATE users SET email = $1, updated_at = now() WHERE id = $2`, e, id); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not update email"})
		}
	}
	if req.Password != nil && *req.Password != "" {
		if !validPassword(*req.Password) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "password must be at least 6 characters"})
		}
		hash, err := hashPassword(*req.Password)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not hash password"})
		}
		if _, err := tx.Exec(c.Context(), `UPDATE users SET password_hash = $1, updated_at = now() WHERE id = $2`, hash, id); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not update password"})
		}
	}
	if req.FullName != nil {
		if _, err := tx.Exec(c.Context(), `UPDATE users SET full_name = $1, updated_at = now() WHERE id = $2`, strings.TrimSpace(*req.FullName), id); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not update full_name"})
		}
	}
	if req.StoreName != nil {
		if _, err := tx.Exec(c.Context(), `UPDATE users SET store_name = $1, updated_at = now() WHERE id = $2`, strings.TrimSpace(*req.StoreName), id); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not update store_name"})
		}
	}
	if req.Phone != nil {
		if _, err := tx.Exec(c.Context(), `UPDATE users SET phone = $1, updated_at = now() WHERE id = $2`, strings.TrimSpace(*req.Phone), id); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not update phone"})
		}
	}
	if req.Address != nil {
		if _, err := tx.Exec(c.Context(), `UPDATE users SET address = $1, updated_at = now() WHERE id = $2`, strings.TrimSpace(*req.Address), id); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not update address"})
		}
	}
	if req.AvatarURL != nil {
		if _, err := tx.Exec(c.Context(), `UPDATE users SET avatar_url = $1, updated_at = now() WHERE id = $2`, strings.TrimSpace(*req.AvatarURL), id); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not update avatar_url"})
		}
	}
	if req.Role != nil {
		r := strings.TrimSpace(*req.Role)
		if r != "subscriber" && r != "admin" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "role must be subscriber or admin"})
		}
		if _, err := tx.Exec(c.Context(), `UPDATE users SET role = $1, updated_at = now() WHERE id = $2`, r, id); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not update role"})
		}
	}
	if req.Approved != nil {
		if _, err := tx.Exec(c.Context(), `UPDATE users SET is_approved = $1, updated_at = now() WHERE id = $2`, *req.Approved, id); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not update is_approved"})
		}
	}
	if req.Status != nil {
		s := strings.TrimSpace(*req.Status)
		if s != "" {
			if _, err := tx.Exec(c.Context(), `UPDATE users SET status = $1, updated_at = now() WHERE id = $2`, s, id); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not update status"})
			}
		}
	}
	if req.PlanName != nil {
		p := strings.TrimSpace(*req.PlanName)
		if p != "" {
			if _, err := tx.Exec(c.Context(), `UPDATE users SET plan_name = $1, updated_at = now() WHERE id = $2`, p, id); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not update plan_name"})
			}
		}
	}
	if req.SubscriptionEndsAt != nil {
		sea := strings.TrimSpace(*req.SubscriptionEndsAt)
		if sea != "" {
			if parsedT, err := time.Parse(time.RFC3339, sea); err == nil {
				_, _ = tx.Exec(c.Context(), `UPDATE users SET subscription_ends_at = $1, updated_at = now() WHERE id = $2`, parsedT, id)
			} else if parsedDate, err := time.Parse("2006-01-02", sea); err == nil {
				_, _ = tx.Exec(c.Context(), `UPDATE users SET subscription_ends_at = $1, updated_at = now() WHERE id = $2`, parsedDate, id)
			}
		}
	}
	if req.WalletBalance != nil {
		if _, err := tx.Exec(c.Context(), `UPDATE users SET wallet_balance = $1, updated_at = now() WHERE id = $2`, *req.WalletBalance, id); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not update wallet_balance"})
		}
	}

	if err := tx.Commit(c.Context()); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "commit failed"})
	}
	h.audit(c, "UPDATE_USER", "user", itoa(id), map[string]any{"fields": req})
	return c.JSON(fiber.Map{"success": true})
}

// AdminDeleteUser (admin) deletes a subscriber with ON DELETE CASCADE.
// DELETE /api/admin/users/:id
func (h *AdminHandler) AdminDeleteUser(c *fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user id"})
	}
	cl := middleware.ClaimsFrom(c)
	if cl != nil && cl.UserID == id {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "cannot delete your own admin account"})
	}
	var email, name, role string
	if err := h.Pool.QueryRow(c.Context(), `SELECT COALESCE(email, ''), COALESCE(full_name, ''), COALESCE(role, '') FROM users WHERE id = $1`, id).Scan(&email, &name, &role); err != nil {
		if err == pgx.ErrNoRows {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
	}
	if strings.EqualFold(role, "system") || strings.HasSuffix(strings.ToLower(email), "@venus.internal") {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "لا يمكن تعديل أو حذف حسابات النظام الداخلية"})
	}
	res, err := h.Pool.Exec(c.Context(), `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
	}
	if res.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
	}
	h.audit(c, "DELETE_USER", "user", itoa(id), map[string]any{"email": email, "full_name": name, "deleted_at": time.Now()})
	return c.JSON(fiber.Map{"success": true})
}

// ---------------------------------------------------------------------------
// R5A: Digital cards management (admin CRUD + public list)
// ---------------------------------------------------------------------------

// ListDigitalCards (public to authenticated users) returns active cards.
// GET /api/digital-cards
func (h *AdminHandler) ListDigitalCards(c *fiber.Ctx) error {
	// Admins see every card (including inactive); subscribers only active ones.
	query := `SELECT id, category_id, title, category, image_url, buy_price, sell_price, active, created_at, updated_at
		  FROM digital_cards`
	if cl := middleware.ClaimsFrom(c); cl == nil || cl.Role != "admin" {
		query += ` WHERE active = TRUE`
	}
	query += ` ORDER BY category, title`
	rows, err := h.Pool.Query(c.Context(), query)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
	}
	defer rows.Close()
	out := make([]fiber.Map, 0)
	for rows.Next() {
		var (
			id         int64
			categoryID *int64
			title      string
			category   string
			imageURL   string
			buyPrice   float64
			sellPrice  float64
			active     bool
			createdAt  time.Time
			updatedAt  time.Time
		)
		if err := rows.Scan(&id, &categoryID, &title, &category, &imageURL, &buyPrice, &sellPrice, &active, &createdAt, &updatedAt); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "scan error"})
		}
		out = append(out, fiber.Map{
			"id": id, "category_id": categoryID, "title": title, "category": category,
			"image_url": imageURL, "buy_price": buyPrice, "sell_price": sellPrice,
			"active": active, "created_at": createdAt, "updated_at": updatedAt,
		})
	}
	return c.JSON(out)
}

type digitalCardRequest struct {
	CategoryID *int64  `json:"category_id"`
	Title      string  `json:"title"`
	Category   string  `json:"category"`
	ImageURL   string  `json:"image_url"`
	BuyPrice   float64 `json:"buy_price"`
	SellPrice  float64 `json:"sell_price"`
	Active     *bool   `json:"active"`
}

// AdminSaveDigitalCard (admin) creates or updates a digital card.
// POST /api/admin/digital-cards  |  PUT /api/admin/digital-cards/:id
func (h *AdminHandler) AdminSaveDigitalCard(c *fiber.Ctx) error {
	var req digitalCardRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid JSON body"})
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" || req.BuyPrice < 0 || req.SellPrice < 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "title, buy_price and sell_price are required"})
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	}

	idParam := strings.TrimSpace(c.Params("id"))
	if idParam == "" {
		var id int64
		err := h.Pool.QueryRow(c.Context(),
			`INSERT INTO digital_cards (category_id, title, category, image_url, buy_price, sell_price, active)
			 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
			req.CategoryID, req.Title, strings.TrimSpace(req.Category), strings.TrimSpace(req.ImageURL),
			req.BuyPrice, req.SellPrice, active,
		).Scan(&id)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
		}
		h.audit(c, "CREATE_CARD", "digital_card", itoa(id), map[string]any{"title": req.Title})
		if h.Hub != nil {
			h.Hub.Broadcast(0, "digital_cards", fiber.Map{"action": "created", "id": id})
		}
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": id, "success": true})
	}

	id, err := paramID(c)
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid card id"})
	}
	res, err := h.Pool.Exec(c.Context(),
		`UPDATE digital_cards SET category_id = $1, title = $2, category = $3, image_url = $4,
		 buy_price = $5, sell_price = $6, active = $7, updated_at = now() WHERE id = $8`,
		req.CategoryID, req.Title, strings.TrimSpace(req.Category), strings.TrimSpace(req.ImageURL),
		req.BuyPrice, req.SellPrice, active, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
	}
	if res.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "card not found"})
	}
	h.audit(c, "UPDATE_CARD", "digital_card", itoa(id), map[string]any{"title": req.Title})
	if h.Hub != nil {
		h.Hub.Broadcast(0, "digital_cards", fiber.Map{"action": "updated", "id": id})
	}
	return c.JSON(fiber.Map{"success": true})
}

// AdminDeleteDigitalCard (admin) removes a card.
// DELETE /api/admin/digital-cards/:id
func (h *AdminHandler) AdminDeleteDigitalCard(c *fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid card id"})
	}
	res, err := h.Pool.Exec(c.Context(), `DELETE FROM digital_cards WHERE id = $1`, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
	}
	if res.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "card not found"})
	}
	h.audit(c, "DELETE_CARD", "digital_card", itoa(id), map[string]any{"deleted_at": time.Now()})
	if h.Hub != nil {
		h.Hub.Broadcast(0, "digital_cards", fiber.Map{"action": "deleted", "id": id})
	}
	return c.JSON(fiber.Map{"success": true})
}

// AdminAdjustWallet atomically updates a subscriber's wallet balance.
// Guarded by Double-Entry Ledger, SHA-256 hash chaining, and B2B overdraft limits.
// POST /api/admin/users/:id/wallet or POST /api/admin/wallet/credit
func (h *AdminHandler) AdminAdjustWallet(c *fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil || id <= 0 {
		var b struct {
			UserID       int64   `json:"user_id"`
			TargetUserID string  `json:"target_user_id"`
			Amount       float64 `json:"amount"`
			Note         string  `json:"note"`
		}
		_ = c.BodyParser(&b)
		if b.UserID > 0 {
			id = b.UserID
		} else if b.TargetUserID != "" {
			if parsed, pErr := strconv.ParseInt(b.TargetUserID, 10, 64); pErr == nil {
				id = parsed
			}
		}
	}
	if id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "valid user id required"})
	}

	var req struct {
		Type   string  `json:"type"`
		Amount float64 `json:"amount"`
		Note   string  `json:"note"`
		Notes  string  `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid JSON body"})
	}
	if math.IsNaN(req.Amount) || math.IsInf(req.Amount, 0) || req.Amount == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "amount must be a finite non-zero number"})
	}
	adjType := strings.ToLower(strings.TrimSpace(req.Type))
	if adjType == "debit" && req.Amount > 0 {
		req.Amount = -req.Amount
	} else if adjType == "credit" && req.Amount < 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "credit amount must be positive"})
	}

	note := strings.TrimSpace(req.Note)
	if note == "" {
		note = strings.TrimSpace(req.Notes)
	}
	if note == "" {
		if req.Amount > 0 {
			note = "شحن رصيد يدوي من الإدارة"
		} else {
			note = "خصم رصيد يدوي من الإدارة"
		}
	}

	adminID := middleware.UserID(c)
	amountIQD := int64(req.Amount)
	idempotencyKey := c.Get("Idempotency-Key")

	tx, err := h.Pool.Begin(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
	}
	defer tx.Rollback(c.Context())

	var targetRole, targetEmail string
	if err := tx.QueryRow(c.Context(), `SELECT COALESCE(role, ''), COALESCE(email, '') FROM users WHERE id = $1`, id).Scan(&targetRole, &targetEmail); err != nil {
		if err == pgx.ErrNoRows {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
	}
	if strings.EqualFold(targetRole, "system") || strings.HasSuffix(strings.ToLower(targetEmail), "@venus.internal") {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "لا يمكن تعديل رصيد حسابات النظام الداخلية"})
	}

	// Fraud check if debit
	if amountIQD < 0 && h.FraudEngine != nil {
		eval, fErr := h.FraudEngine.Evaluate(c.Context(), tx, fraud.CheckRequest{
			UserID:    id,
			AmountIQD: -amountIQD,
			TxType:    "adjustment",
			IPAddress: c.IP(),
		})
		if fErr == nil && eval != nil && !eval.Allowed {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error":   "تم رفض العملية آلياً: " + eval.Reason,
				"action":  eval.ActionTaken,
			})
		}
	}

	var newBalance float64
	if h.LedgerSvc != nil {
		entries, lErr := h.LedgerSvc.RecordAdminAdjustment(c.Context(), tx, id, amountIQD, adminID, note, idempotencyKey)
		if lErr != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": lErr.Error()})
		}
		for _, e := range entries {
			if e.AccountID == id {
				newBalance = float64(e.BalanceAfter)
			}
		}
	} else {
		var curBal float64
		var creditLim int64
		err = tx.QueryRow(c.Context(),
			`SELECT COALESCE(wallet_balance, 0), COALESCE(credit_limit, 0) FROM users WHERE id = $1 FOR UPDATE`, id,
		).Scan(&curBal, &creditLim)
		if err == pgx.ErrNoRows {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
		}
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not lock user wallet"})
		}
		if curBal+req.Amount < float64(-creditLim) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "الرصيد غير كافٍ لإتمام الخصم ضمن سقف الائتمان"})
		}
		err = tx.QueryRow(c.Context(),
			`UPDATE users
			 SET wallet_balance = COALESCE(wallet_balance, 0) + $1,
			     updated_at = now()
			 WHERE id = $2
			 RETURNING wallet_balance`, req.Amount, id,
		).Scan(&newBalance)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not update wallet balance"})
		}
	}

	absAmount := req.Amount
	kind := "admin_credit"
	if absAmount < 0 {
		absAmount = -absAmount
		kind = "admin_debit"
	}
	_, _ = tx.Exec(c.Context(),
		`INSERT INTO wallet_ledger (user_id, amount, kind, provider, status, note, completed_at)
		 VALUES ($1, $2, $3, 'admin', 'success', $4, now())`,
		id, absAmount, kind, note)

	if err := tx.Commit(c.Context()); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "commit failed"})
	}

	h.audit(c, "WALLET_ADJUST", "user", itoa(id), map[string]any{
		"amount": req.Amount, "new_balance": newBalance, "note": note,
	})

	if h.Hub != nil {
		h.Hub.Broadcast(id, "wallet_updated", fiber.Map{
			"user_id": id, "wallet_balance": newBalance, "amount": req.Amount, "note": note,
		})
	}

	return c.JSON(fiber.Map{
		"success":        true,
		"user_id":        id,
		"wallet_balance": newBalance,
		"amount":         req.Amount,
		"message":        "تم تعديل الرصيد بنجاح وتسجيل قيد دفتر الأستاذ المحاسبي",
	})
}

// AdminCreateUser allows Super Admin to add another Admin or Subscriber directly.
// POST /api/admin/users
func (h *AdminHandler) AdminCreateUser(c *fiber.Ctx) error {
	var req struct {
		Email     string `json:"email"`
		Password  string `json:"password"`
		FullName  string `json:"full_name"`
		StoreName string `json:"store_name"`
		Phone     string `json:"phone"`
		Role      string `json:"role"` // "admin" or "subscriber"
		Plan      string `json:"plan"` // "مشترك تجريبي", "سوبر اقتصادي", "بلص", "أعمال"
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid JSON body"})
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if !validEmail(req.Email) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid email"})
	}
	if !validPassword(req.Password) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "password must be at least 6 characters"})
	}

	role := strings.ToLower(strings.TrimSpace(req.Role))
	if role != "admin" {
		role = "subscriber"
	}

	planName := strings.TrimSpace(req.Plan)
	var intervalStr string
	if role == "admin" {
		planName = "vip"
		intervalStr = "3650 days"
	} else {
		switch planName {
		case "أعمال":
			intervalStr = "365 days"
		case "بلص":
			intervalStr = "180 days"
		case "سوبر اقتصادي":
			intervalStr = "30 days"
		default:
			planName = "مشترك تجريبي"
			intervalStr = "2 days"
		}
	}

	hash, err := hashPassword(req.Password)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not hash password"})
	}

	var (
		id                 int64
		subscriptionEndsAt time.Time
	)
	err = h.Pool.QueryRow(c.Context(),
		`INSERT INTO users (email, password_hash, full_name, store_name, phone, role, is_approved, status, plan_name, subscription_ends_at)
		 VALUES ($1, $2, $3, $4, $5, $6, TRUE, 'active', $7, now() + ($8 || ' days')::interval)
		 ON CONFLICT (email) DO NOTHING
		 RETURNING id, subscription_ends_at`,
		req.Email, hash, strings.TrimSpace(req.FullName), strings.TrimSpace(req.StoreName),
		strings.TrimSpace(req.Phone), role, planName, strings.TrimSuffix(intervalStr, " days"),
	).Scan(&id, &subscriptionEndsAt)
	if err == pgx.ErrNoRows {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "email already registered"})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error: " + err.Error()})
	}

	h.audit(c, "CREATE_USER", "user", itoa(id), map[string]any{
		"email": req.Email, "role": role, "plan": planName, "full_name": req.FullName,
	})

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"id":      id,
		"user": fiber.Map{
			"id":                   id,
			"email":                req.Email,
			"full_name":            req.FullName,
			"store_name":           req.StoreName,
			"phone":                req.Phone,
			"role":                 role,
			"is_approved":          true,
			"status":               "active",
			"plan_name":            planName,
			"subscription_ends_at": subscriptionEndsAt,
		},
	})
}

// superAdminEmail reads SUPER_ADMIN_EMAIL (default Mahmoudraheem76@gmail.com).
func superAdminEmail() string {
	if v := os.Getenv("SUPER_ADMIN_EMAIL"); v != "" {
		return strings.ToLower(strings.TrimSpace(v))
	}
	return "mahmoudraheem76@gmail.com"
}

// GenerateActivationCodes creates new pre-paid subscriber activation codes.
// POST /api/admin/activation-codes/generate
func (h *AdminHandler) GenerateActivationCodes(c *fiber.Ctx) error {
	var req struct {
		PlanName     string  `json:"plan_name"`
		DurationDays int     `json:"duration_days"`
		PriceIQD     float64 `json:"price_iqd"`
		Count        int     `json:"count"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid JSON"})
	}
	if req.PriceIQD < 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "price_iqd must be >= 0"})
	}
	if req.PlanName == "" {
		req.PlanName = "سوبر اقتصادي"
	}
	if req.DurationDays <= 0 {
		req.DurationDays = 30
	}
	if req.Count <= 0 {
		req.Count = 1
	}
	if req.Count > 50 {
		req.Count = 50
	}

	tx, err := h.Pool.Begin(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
	}
	defer tx.Rollback(c.Context())

	codes := make([]fiber.Map, 0, req.Count)
	for i := 0; i < req.Count; i++ {
		code := fmt.Sprintf("VENUS-%dD-%s", req.DurationDays, strings.ToUpper(uuid.New().String()[:8]))
		var id int64
		var createdAt time.Time
		err := tx.QueryRow(c.Context(),
			`INSERT INTO activation_codes (code, plan_name, duration_days, price_iqd, is_used, created_at)
			 VALUES ($1, $2, $3, $4, FALSE, now())
			 RETURNING id, created_at`, code, req.PlanName, req.DurationDays, req.PriceIQD,
		).Scan(&id, &createdAt)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "فشل توليد الأكواد: " + err.Error()})
		}
		codes = append(codes, fiber.Map{
			"id":            id,
			"code":          code,
			"plan_name":     req.PlanName,
			"duration_days": req.DurationDays,
			"price_iqd":     req.PriceIQD,
			"is_used":       false,
			"created_at":    createdAt,
		})
	}
	if err := tx.Commit(c.Context()); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "commit failed"})
	}

	h.audit(c, "GENERATE_ACTIVATION_CODES", "activation_codes", req.PlanName, map[string]any{
		"count":         len(codes),
		"duration_days": req.DurationDays,
		"price_iqd":     req.PriceIQD,
	})

	return c.JSON(fiber.Map{
		"success": true,
		"codes":   codes,
	})
}

// ListActivationCodes lists all generated activation codes and their usage status.
// GET /api/admin/activation-codes
func (h *AdminHandler) ListActivationCodes(c *fiber.Ctx) error {
	rows, err := h.Pool.Query(c.Context(),
		`SELECT c.id, c.code, c.plan_name, c.duration_days, c.price_iqd, c.is_used,
		        c.used_at, COALESCE(u.email, ''), c.created_at
		 FROM activation_codes c
		 LEFT JOIN users u ON u.id = c.used_by_user_id
		 ORDER BY c.created_at DESC LIMIT 200`)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
	}
	defer rows.Close()

	list := make([]fiber.Map, 0)
	for rows.Next() {
		var (
			id           int64
			code         string
			planName     string
			durationDays int
			price        float64
			isUsed       bool
			usedAt       *time.Time
			usedByEmail  string
			createdAt    time.Time
		)
		if err := rows.Scan(&id, &code, &planName, &durationDays, &price, &isUsed, &usedAt, &usedByEmail, &createdAt); err == nil {
			list = append(list, fiber.Map{
				"id":            id,
				"code":          code,
				"plan_name":     planName,
				"duration_days": durationDays,
				"price_iqd":     price,
				"is_used":       isUsed,
				"used_at":       usedAt,
				"used_by_email": usedByEmail,
				"created_at":    createdAt,
			})
		}
	}
	return c.JSON(list)
}

// GetAdminStats returns live KPIs and system metrics for the Admin Console dashboard.
// GET /api/admin/stats
func (h *AdminHandler) GetAdminStats(c *fiber.Ctx) error {
	ctx := c.Context()

	var (
		totalSubscribers   int64
		activeSubscribers  int64
		totalAdmins        int64
		totalWalletBalance float64
	)
	_ = h.Pool.QueryRow(ctx, `SELECT
		COUNT(*) FILTER (WHERE COALESCE(role, '') NOT IN ('admin', 'superadmin', 'super_admin', 'platform_admin', 'system') AND lower(email) NOT LIKE '%@venus.internal'),
		COUNT(*) FILTER (WHERE COALESCE(role, '') NOT IN ('admin', 'superadmin', 'super_admin', 'platform_admin', 'system') AND lower(email) NOT LIKE '%@venus.internal' AND (status = 'active' OR status IS NULL)),
		COUNT(*) FILTER (WHERE COALESCE(role, '') IN ('admin', 'superadmin', 'super_admin', 'platform_admin') AND lower(email) NOT LIKE '%@venus.internal'),
		COALESCE(SUM(wallet_balance) FILTER (WHERE COALESCE(role, '') <> 'system' AND lower(email) NOT LIKE '%@venus.internal'), 0)
		FROM users`).Scan(&totalSubscribers, &activeSubscribers, &totalAdmins, &totalWalletBalance)

	var (
		simSalesCount  int64
		simSalesProfit float64
	)
	_ = h.Pool.QueryRow(ctx, `SELECT COUNT(*), COALESCE(SUM(profit), 0) FROM sim_sales WHERE is_deleted = FALSE`).Scan(&simSalesCount, &simSalesProfit)

	var (
		creditSalesCount  int64
		creditSalesProfit float64
	)
	_ = h.Pool.QueryRow(ctx, `SELECT COUNT(*), COALESCE(SUM(profit), 0) FROM credit_sales WHERE is_deleted = FALSE`).Scan(&creditSalesCount, &creditSalesProfit)

	var (
		totalCodes  int64
		activeCodes int64
	)
	_ = h.Pool.QueryRow(ctx, `SELECT COUNT(*), COUNT(*) FILTER (WHERE is_used = FALSE) FROM activation_codes`).Scan(&totalCodes, &activeCodes)

	var (
		totalZainCash   int64
		successZainCash int64
		totalZainAmount float64
	)
	_ = h.Pool.QueryRow(ctx, `SELECT COUNT(*), COUNT(*) FILTER (WHERE status = 'SUCCESS'), COALESCE(SUM(amount) FILTER (WHERE status = 'SUCCESS'), 0) FROM zaincash_transactions`).Scan(&totalZainCash, &successZainCash, &totalZainAmount)

	var (
		activeCardsCount int64
	)
	_ = h.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM digital_cards WHERE active = TRUE`).Scan(&activeCardsCount)

	var (
		totalVouchers     int64
		availableVouchers int64
	)
	_ = h.Pool.QueryRow(ctx, `SELECT COUNT(*), COUNT(*) FILTER (WHERE is_sold = FALSE) FROM vouchers_vault`).Scan(&totalVouchers, &availableVouchers)

	var (
		totalAuditLogs int64
	)
	_ = h.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM audit_logs`).Scan(&totalAuditLogs)

	nowBaghdad := time.Now().In(time.Local).Format("2006-01-02 15:04:05")

	return c.JSON(fiber.Map{
		"success":              true,
		"total_subscribers":    totalSubscribers,
		"active_subscribers":   activeSubscribers,
		"total_admins":         totalAdmins,
		"total_wallet_balance": totalWalletBalance,
		"sim_sales_count":      simSalesCount,
		"sim_sales_profit":     simSalesProfit,
		"credit_sales_count":   creditSalesCount,
		"credit_sales_profit":  creditSalesProfit,
		"total_sales_profit":   simSalesProfit + creditSalesProfit,
		"total_sales_count":    simSalesCount + creditSalesCount,
		"total_codes":          totalCodes,
		"active_codes":         activeCodes,
		"total_zaincash":       totalZainCash,
		"success_zaincash":     successZainCash,
		"total_zain_amount":    totalZainAmount,
		"active_cards_count":   activeCardsCount,
		"total_vouchers":       totalVouchers,
		"available_vouchers":   availableVouchers,
		"total_audit_logs":     totalAuditLogs,
		"baghdad_time":         nowBaghdad,
		"db_status":            "متصل وقيد التشغيل",
	})
}

// ListZainCashTransactions returns all ZainCash transactions for the admin ledger.
// GET /api/admin/zaincash-transactions
func (h *AdminHandler) ListZainCashTransactions(c *fiber.Ctx) error {
	rows, err := h.Pool.Query(c.Context(),
		`SELECT z.id, z.order_id, z.transaction_id, z.user_id, COALESCE(u.email, ''), COALESCE(u.full_name, ''),
		        COALESCE(u.store_name, ''), z.amount, z.msisdn, z.purpose, z.plan_key, z.status,
		        z.created_at, z.completed_at
		 FROM zaincash_transactions z
		 LEFT JOIN users u ON u.id = z.user_id
		 ORDER BY z.created_at DESC LIMIT 200`)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
	}
	defer rows.Close()

	list := make([]fiber.Map, 0)
	for rows.Next() {
		var (
			id          int64
			orderID     string
			txID        string
			userID      *int64
			email       string
			fullName    string
			storeName   string
			amount      float64
			msisdn      string
			purpose     string
			planKey     string
			status      string
			createdAt   time.Time
			completedAt *time.Time
		)
		if err := rows.Scan(&id, &orderID, &txID, &userID, &email, &fullName, &storeName, &amount, &msisdn, &purpose, &planKey, &status, &createdAt, &completedAt); err == nil {
			list = append(list, fiber.Map{
				"id":             id,
				"order_id":       orderID,
				"transaction_id": txID,
				"user_id":        userID,
				"email":          email,
				"full_name":      fullName,
				"store_name":     storeName,
				"amount":         amount,
				"msisdn":         msisdn,
				"purpose":        purpose,
				"plan_key":       planKey,
				"status":         status,
				"created_at":     createdAt,
				"completed_at":   completedAt,
			})
		}
	}
	return c.JSON(list)
}

// AdminManageSubscription handles full subscription control for a subscriber.
// POST /api/admin/users/:id/subscription
func (h *AdminHandler) AdminManageSubscription(c *fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user id"})
	}

	var req struct {
		Action   string `json:"action"`    // "set_plan", "add_days", "sub_days", "cancel"
		PlanName string `json:"plan_name"` // e.g. "سوبر اقتصادي", "بلص", "أعمال", "مشترك تجريبي"
		Days     int    `json:"days"`      // number of days to extend or reduce
		Note     string `json:"note"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid JSON body"})
	}

	tx, err := h.Pool.Begin(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
	}
	defer tx.Rollback(c.Context())

	var (
		currentPlan   string
		currentEndsAt *time.Time
		walletBal     float64
		statusVal     string
	)
	err = tx.QueryRow(c.Context(),
		`SELECT COALESCE(plan_name, 'مشترك تجريبي'), subscription_ends_at, COALESCE(wallet_balance, 0), COALESCE(status, 'active')
		 FROM users WHERE id = $1 FOR UPDATE`, id).Scan(&currentPlan, &currentEndsAt, &walletBal, &statusVal)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
	}

	var updatedPlan = currentPlan
	var updatedEndsAt = currentEndsAt
	var updatedStatus = statusVal

	switch req.Action {
	case "set_plan":
		newPlan := strings.TrimSpace(req.PlanName)
		if newPlan == "" {
			newPlan = "مشترك تجريبي"
		}
		days := req.Days
		if days <= 0 {
			switch newPlan {
			case "أعمال":
				days = 365
			case "بلص":
				days = 180
			case "سوبر اقتصادي":
				days = 30
			default:
				days = 2
			}
		}
		updatedPlan = newPlan
		updatedStatus = "active"
		err = tx.QueryRow(c.Context(),
			`UPDATE users
			 SET plan_name = $1,
			     subscription_ends_at = GREATEST(COALESCE(subscription_ends_at, now()), now()) + ($2 || ' days')::interval,
			     status = 'active',
			     updated_at = now()
			 WHERE id = $3
			 RETURNING subscription_ends_at`, newPlan, itoa(int64(days)), id).Scan(&updatedEndsAt)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not update plan: " + err.Error()})
		}

	case "add_days":
		days := req.Days
		if days <= 0 {
			days = 30
		}
		updatedStatus = "active"
		err = tx.QueryRow(c.Context(),
			`UPDATE users
			 SET subscription_ends_at = GREATEST(COALESCE(subscription_ends_at, now()), now()) + ($1 || ' days')::interval,
			     status = 'active',
			     updated_at = now()
			 WHERE id = $2
			 RETURNING subscription_ends_at`, itoa(int64(days)), id).Scan(&updatedEndsAt)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not extend subscription: " + err.Error()})
		}

	case "sub_days":
		days := req.Days
		if days <= 0 {
			days = 7
		}
		err = tx.QueryRow(c.Context(),
			`UPDATE users
			 SET subscription_ends_at = COALESCE(subscription_ends_at, now()) - ($1 || ' days')::interval,
			     updated_at = now()
			 WHERE id = $2
			 RETURNING subscription_ends_at`, itoa(int64(days)), id).Scan(&updatedEndsAt)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not reduce subscription: " + err.Error()})
		}

	case "cancel":
		updatedPlan = "منتهي"
		updatedStatus = "expired"
		err = tx.QueryRow(c.Context(),
			`UPDATE users
			 SET subscription_ends_at = now() - interval '1 hour',
			     plan_name = 'منتهي',
			     updated_at = now()
			 WHERE id = $1
			 RETURNING subscription_ends_at`, id).Scan(&updatedEndsAt)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not cancel subscription: " + err.Error()})
		}

	default:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "unknown action"})
	}

	if err := tx.Commit(c.Context()); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "commit failed: " + err.Error()})
	}

	h.audit(c, "MANAGE_SUBSCRIPTION", "user", itoa(id), map[string]any{
		"action": req.Action, "plan": updatedPlan, "ends_at": updatedEndsAt, "days": req.Days, "note": req.Note,
	})

	// Real-time broadcast to mobile app via WebSocket
	if h.Hub != nil {
		h.Hub.Broadcast(id, "subscription_updated", fiber.Map{
			"user_id":              id,
			"plan_name":            updatedPlan,
			"subscription_plan":    updatedPlan,
			"subscription_ends_at": updatedEndsAt,
			"status":               updatedStatus,
			"action":               req.Action,
		})
	}

	return c.JSON(fiber.Map{
		"success":              true,
		"message":              "تم تعديل اشتراك المشترك بنجاح",
		"plan_name":            updatedPlan,
		"subscription_ends_at": updatedEndsAt,
		"status":               updatedStatus,
	})
}

// LockUserDevice binds or unbinds a subscriber's account to their registered device fingerprint.
// POST /api/admin/users/:id/lock-device
func (h *AdminHandler) LockUserDevice(c *fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user id"})
	}
	var req struct {
		IsLocked *bool `json:"is_locked"`
		Locked   *bool `json:"locked"`
	}
	_ = c.BodyParser(&req)

	locked := true
	if req.IsLocked != nil {
		locked = *req.IsLocked
	} else if req.Locked != nil {
		locked = *req.Locked
	}

	res, err := h.Pool.Exec(c.Context(),
		`UPDATE users SET is_device_locked = $1, updated_at = now() WHERE id = $2`,
		locked, id,
	)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
	}
	if res.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
	}

	h.audit(c, "LOCK_DEVICE", "user", itoa(id), map[string]any{"is_device_locked": locked})
	return c.JSON(fiber.Map{
		"success":          true,
		"user_id":          id,
		"is_device_locked": locked,
		"message":          "تم تحديث حالة قيد الجهاز بنجاح",
	})
}

// ResetUserDevice clears the registered device fingerprint and unlocks the subscriber account.
// POST /api/admin/users/:id/reset-device
func (h *AdminHandler) ResetUserDevice(c *fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user id"})
	}

	res, err := h.Pool.Exec(c.Context(),
		`UPDATE users SET device_id = '', device_model = '', is_device_locked = FALSE, updated_at = now() WHERE id = $1`,
		id,
	)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
	}
	if res.RowsAffected() == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
	}

	h.audit(c, "RESET_DEVICE", "user", itoa(id), map[string]any{"reset_at": time.Now()})
	if h.Hub != nil {
		h.Hub.Broadcast(id, "device_reset", fiber.Map{"user_id": id})
	}
	return c.JSON(fiber.Map{
		"success": true,
		"user_id": id,
		"message": "تم إعادة تعيين بصمة الجهاز وفك القفل بنجاح",
	})
}

// itoa is a tiny int64 -> string helper to avoid importing strconv everywhere.
func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
