package cards

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"venus_backend/internal/middleware"
	"venus_backend/internal/vault"
)

// Handler serves /api/v2/cards endpoints using AES-256-GCM voucher encryption.
type Handler struct {
	Pool  *pgxpool.Pool
	Vault *vault.Cipher
}

// CardDTO represents a catalog card with live available voucher count.
type CardDTO struct {
	ID             int64   `json:"id"`
	ClientID       string  `json:"client_id"`
	ProviderKey    string  `json:"provider_key"`
	Category       string  `json:"category"`
	Title          string  `json:"title"`
	WholesalePrice int64   `json:"wholesale_price"`
	RetailPrice    int64   `json:"retail_price"`
	Profit         int64   `json:"profit"`
	ImageURL       *string `json:"image_url,omitempty"`
	IsPopular      bool    `json:"is_popular"`
	AvailableStock int64   `json:"available_stock"`
}

// SaleDTO represents a purchased digital voucher with decrypted PIN strictly for its owner.
type SaleDTO struct {
	ID             int64     `json:"id"`
	ClientID       string    `json:"client_id"`
	CardID         *int64    `json:"card_id,omitempty"`
	VoucherID      *int64    `json:"voucher_id,omitempty"`
	CardTitle      string    `json:"card_title"`
	Operator       string    `json:"operator"`
	Category       string    `json:"category"`
	WholesalePrice int64     `json:"wholesale_price"`
	RetailPrice    int64     `json:"retail_price"`
	ProfitAmount   int64     `json:"profit_amount"`
	SerialNumber   string    `json:"serial_number"`
	PinCode        string    `json:"pin_code"`
	SoldAt         time.Time `json:"sold_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func parseTimeFilter(raw string, endOfDay bool) (time.Time, error) {
	s := strings.TrimSpace(raw)
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), nil
		}
	}
	if d, err := time.Parse("2006-01-02", s); err == nil {
		loc, lErr := time.LoadLocation("Asia/Baghdad")
		if lErr != nil {
			loc = time.FixedZone("UTC+3", 3*3600)
		}
		if endOfDay {
			return time.Date(d.Year(), d.Month(), d.Day(), 23, 59, 59, 999999999, loc).UTC(), nil
		}
		return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc).UTC(), nil
	}
	return time.Time{}, fmt.Errorf("invalid timestamp")
}

// List handles GET /api/v2/cards?category=.
func (h *Handler) List(c *fiber.Ctx) error {
	category := strings.TrimSpace(c.Query("category"))
	clauses := []string{"dc.deleted_at IS NULL", "dc.is_active = TRUE"}
	args := []any{}

	if category != "" && category != "الكل" {
		if category == "الأكثر شعبية" {
			clauses = append(clauses, "dc.is_popular = TRUE")
		} else {
			args = append(args, category)
			clauses = append(clauses, fmt.Sprintf("dc.category = $%d", len(args)))
		}
	}

	sql := `SELECT dc.id, dc.client_id::text, dc.provider_key, dc.category, dc.title,
	               dc.cost_amount, dc.sell_amount, dc.image_url, dc.is_popular,
	               COUNT(v.id) AS available_stock
	        FROM digital_cards dc
	        LEFT JOIN vouchers v
	          ON v.card_id = dc.id AND v.status = 'available' AND v.deleted_at IS NULL
	        WHERE ` + strings.Join(clauses, " AND ") + `
	        GROUP BY dc.id
	        ORDER BY dc.sort_order ASC, dc.is_popular DESC, dc.id ASC`

	rows, err := h.Pool.Query(c.Context(), sql, args...)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر جلب قائمة البطاقات الرقمية")
	}
	defer rows.Close()

	cards := make([]CardDTO, 0)
	for rows.Next() {
		var item CardDTO
		if err := rows.Scan(
			&item.ID, &item.ClientID, &item.ProviderKey, &item.Category, &item.Title,
			&item.WholesalePrice, &item.RetailPrice, &item.ImageURL, &item.IsPopular,
			&item.AvailableStock,
		); err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "scan_error", "تعذر قراءة بيانات البطاقة")
		}
		item.Profit = item.RetailPrice - item.WholesalePrice
		cards = append(cards, item)
	}

	return middleware.OK(c, fiber.Map{"cards": cards})
}

// Purchase handles POST /api/v2/cards/purchase (strict atomic tx + idempotent on user_id, client_id).
func (h *Handler) Purchase(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	var req struct {
		ClientID string `json:"client_id"`
		CardID   int64  `json:"card_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الطلب غير صالحة")
	}
	clientUUID, err := uuid.Parse(strings.TrimSpace(req.ClientID))
	if err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_client_id", "معرف العملية client_id يجب أن يكون UUID صالحاً")
	}
	if req.CardID <= 0 {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_card_id", "يرجى اختيار بطاقة صالحة")
	}

	tx, err := h.Pool.Begin(c.Context())
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر بدء عملية الشراء")
	}
	defer tx.Rollback(c.Context())

	// 1. Idempotency check FIRST: if already purchased with (user_id, client_id), return exact voucher without recharging!
	var (
		existingSale   SaleDTO
		existingEncPin string
	)
	err = tx.QueryRow(c.Context(),
		`SELECT cs.id, cs.client_id::text, cs.card_id, cs.voucher_id,
		        COALESCE(cs.card_title, cs.operator), cs.operator, cs.category,
		        cs.cost_amount, cs.sell_amount, cs.profit_amount,
		        v.serial_number, v.pin_encrypted, cs.sold_at, cs.updated_at
		 FROM credit_sales cs
		 JOIN vouchers v ON v.id = cs.voucher_id
		 WHERE cs.user_id = $1 AND cs.client_id = $2`,
		uid, clientUUID,
	).Scan(
		&existingSale.ID, &existingSale.ClientID, &existingSale.CardID, &existingSale.VoucherID,
		&existingSale.CardTitle, &existingSale.Operator, &existingSale.Category,
		&existingSale.WholesalePrice, &existingSale.RetailPrice, &existingSale.ProfitAmount,
		&existingSale.SerialNumber, &existingEncPin, &existingSale.SoldAt, &existingSale.UpdatedAt,
	)
	if err == nil {
		pin, dErr := h.Vault.Decrypt(existingEncPin)
		if dErr != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "decrypt_error", "تعذر فك تشفير رمز البطاقة")
		}
		existingSale.PinCode = pin
		var bal int64
		_ = tx.QueryRow(c.Context(), `SELECT wallet_balance FROM users WHERE id = $1`, uid).Scan(&bal)
		_ = tx.Commit(c.Context())
		return middleware.OK(c, fiber.Map{
			"sale":           existingSale,
			"wallet_balance": bal,
			"idempotent":     true,
		})
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر التحقق من سجل العملية")
	}

	// Fetch card pricing.
	var (
		providerKey    string
		category       string
		title          string
		wholesalePrice int64
		retailPrice    int64
	)
	err = tx.QueryRow(c.Context(),
		`SELECT provider_key, category, title, cost_amount, sell_amount
		 FROM digital_cards
		 WHERE id = $1 AND is_active = TRUE AND deleted_at IS NULL`,
		req.CardID,
	).Scan(&providerKey, &category, &title, &wholesalePrice, &retailPrice)
	if errors.Is(err, pgx.ErrNoRows) {
		return middleware.Fail(c, fiber.StatusNotFound, "card_not_found", "البطاقة غير متاحة حالياً")
	}
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر قراءة بيانات البطاقة")
	}

	// 2. Lock user wallet row FOR UPDATE and validate balance.
	var balance int64
	if err := tx.QueryRow(c.Context(),
		`SELECT wallet_balance FROM users WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`,
		uid,
	).Scan(&balance); err != nil {
		return middleware.Fail(c, fiber.StatusNotFound, "user_not_found", "المستخدم غير موجود")
	}
	if balance < wholesalePrice {
		return middleware.Fail(c, fiber.StatusBadRequest, "insufficient_balance", "رصيد المحفظة غير كافٍ لشراء هذه البطاقة")
	}

	// 3. Lock ONE available voucher using FOR UPDATE SKIP LOCKED (prevents double-selling under concurrency).
	var (
		voucherID    int64
		serialNumber string
		pinEncrypted string
	)
	err = tx.QueryRow(c.Context(),
		`SELECT id, serial_number, pin_encrypted
		 FROM vouchers
		 WHERE card_id = $1 AND status = 'available' AND deleted_at IS NULL
		 ORDER BY id ASC
		 LIMIT 1
		 FOR UPDATE SKIP LOCKED`,
		req.CardID,
	).Scan(&voucherID, &serialNumber, &pinEncrypted)
	if errors.Is(err, pgx.ErrNoRows) {
		return middleware.Fail(c, fiber.StatusConflict, "out_of_stock", "نفذت كمية هذه البطاقة حالياً")
	}
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حجز البطاقة من الخزنة")
	}

	// Decrypt PIN before committing so a corrupt key/payload aborts cleanly without charging!
	plainPin, err := h.Vault.Decrypt(pinEncrypted)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "decrypt_error", "تعذر فك تشفير رمز البطاقة")
	}

	// 4. Deduct wallet, write immutable wallet_transactions, mark voucher sold, insert credit_sales.
	newBalance := balance - wholesalePrice
	if _, err := tx.Exec(c.Context(),
		`UPDATE users SET wallet_balance = $1, updated_at = NOW() WHERE id = $2`,
		newBalance, uid,
	); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر خصم رصيد المحفظة")
	}

	if _, err := tx.Exec(c.Context(),
		`UPDATE vouchers
		 SET status = 'sold', sold_to_id = $1, sold_at = NOW(), updated_at = NOW()
		 WHERE id = $2`,
		uid, voucherID,
	); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تحديث حالة البطاقة")
	}

	note := "شراء بطاقة " + title
	if _, err := tx.Exec(c.Context(),
		`INSERT INTO wallet_transactions (client_id, user_id, tx_type, amount, balance_before, balance_after, ref_type, ref_id, note)
		 VALUES ($1, $2, 'voucher_purchase', $3, $4, $5, 'voucher', $6, $7)`,
		clientUUID, uid, wholesalePrice, balance, newBalance, fmt.Sprintf("%d", voucherID), note,
	); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تسجيل حركة المحفظة")
	}

	profit := retailPrice - wholesalePrice
	var sale SaleDTO
	err = tx.QueryRow(c.Context(),
		`INSERT INTO credit_sales (client_id, user_id, card_id, voucher_id, card_title, operator, category, cost_amount, sell_amount, profit_amount, sold_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW())
		 RETURNING id, client_id::text, card_id, voucher_id, COALESCE(card_title, operator), operator, category,
		           cost_amount, sell_amount, profit_amount, sold_at, updated_at`,
		clientUUID, uid, req.CardID, voucherID, title, providerKey, category, wholesalePrice, retailPrice, profit,
	).Scan(
		&sale.ID, &sale.ClientID, &sale.CardID, &sale.VoucherID, &sale.CardTitle,
		&sale.Operator, &sale.Category, &sale.WholesalePrice, &sale.RetailPrice,
		&sale.ProfitAmount, &sale.SoldAt, &sale.UpdatedAt,
	)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حفظ فاتورة شراء البطاقة")
	}
	sale.SerialNumber = serialNumber
	sale.PinCode = plainPin

	if err := tx.Commit(c.Context()); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر إتمام عملية الشراء")
	}

	return middleware.Created(c, fiber.Map{
		"sale":           sale,
		"wallet_balance": newBalance,
		"idempotent":     false,
	})
}

// ListSales handles GET /api/v2/cards/sales?from=&to=&since=.
func (h *Handler) ListSales(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	fromRaw := strings.TrimSpace(c.Query("from"))
	toRaw := strings.TrimSpace(c.Query("to"))
	sinceRaw := strings.TrimSpace(c.Query("since"))

	clauses := []string{"cs.user_id = $1", "cs.deleted_at IS NULL", "v.sold_to_id = $1"}
	args := []any{uid}

	if fromRaw != "" {
		t, err := parseTimeFilter(fromRaw, false)
		if err != nil {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_from", "صيغة from غير صالحة")
		}
		args = append(args, t)
		clauses = append(clauses, fmt.Sprintf("cs.sold_at >= $%d", len(args)))
	}
	if toRaw != "" {
		t, err := parseTimeFilter(toRaw, true)
		if err != nil {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_to", "صيغة to غير صالحة")
		}
		args = append(args, t)
		clauses = append(clauses, fmt.Sprintf("cs.sold_at <= $%d", len(args)))
	}
	if sinceRaw != "" {
		t, err := parseTimeFilter(sinceRaw, false)
		if err != nil {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_since", "صيغة since غير صالحة")
		}
		args = append(args, t)
		clauses = append(clauses, fmt.Sprintf("cs.updated_at >= $%d", len(args)))
	}

	sql := `SELECT cs.id, cs.client_id::text, cs.card_id, cs.voucher_id,
	               COALESCE(cs.card_title, cs.operator), cs.operator, cs.category,
	               cs.cost_amount, cs.sell_amount, cs.profit_amount,
	               v.serial_number, v.pin_encrypted, cs.sold_at, cs.updated_at
	        FROM credit_sales cs
	        JOIN vouchers v ON v.id = cs.voucher_id
	        WHERE ` + strings.Join(clauses, " AND ") + `
	        ORDER BY cs.sold_at DESC, cs.id DESC`

	rows, err := h.Pool.Query(c.Context(), sql, args...)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر جلب سجل مبيعات البطاقات")
	}
	defer rows.Close()

	out := make([]SaleDTO, 0)
	for rows.Next() {
		var s SaleDTO
		var encPin string
		if err := rows.Scan(
			&s.ID, &s.ClientID, &s.CardID, &s.VoucherID, &s.CardTitle,
			&s.Operator, &s.Category, &s.WholesalePrice, &s.RetailPrice,
			&s.ProfitAmount, &s.SerialNumber, &encPin, &s.SoldAt, &s.UpdatedAt,
		); err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "scan_error", "تعذر قراءة سجل البطاقة")
		}
		pin, err := h.Vault.Decrypt(encPin)
		if err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "decrypt_error", "تعذر فك تشفير أحد رموز البطاقات")
		}
		s.PinCode = pin
		out = append(out, s)
	}

	return middleware.OK(c, fiber.Map{"sales": out})
}
