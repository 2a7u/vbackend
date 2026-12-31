package expenses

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
)

// Handler serves /api/v2/expenses and /api/v2/ledger/summary.
type Handler struct {
	Pool *pgxpool.Pool
}

// ExpenseDTO is the canonical JSON representation of a store expense.
type ExpenseDTO struct {
	ID        int64      `json:"id"`
	ClientID  string     `json:"client_id"`
	Title     string     `json:"title"`
	Category  *string    `json:"category,omitempty"`
	Amount    int64      `json:"amount"`
	Note      *string    `json:"note,omitempty"`
	SpentAt   time.Time  `json:"spent_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

func trimOpt(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil
	}
	return &v
}

func baghdadLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Baghdad")
	if err != nil {
		return time.FixedZone("UTC+3", 3*3600)
	}
	return loc
}

func parseTimeFilter(raw string, endOfDay bool) (time.Time, error) {
	s := strings.TrimSpace(raw)
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), nil
		}
	}
	if d, err := time.Parse("2006-01-02", s); err == nil {
		loc := baghdadLocation()
		if endOfDay {
			return time.Date(d.Year(), d.Month(), d.Day(), 23, 59, 59, 999999999, loc).UTC(), nil
		}
		return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc).UTC(), nil
	}
	return time.Time{}, fmt.Errorf("invalid timestamp")
}

// List handles GET /api/v2/expenses.
func (h *Handler) List(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	includeDeleted := strings.EqualFold(strings.TrimSpace(c.Query("include_deleted")), "true")
	fromRaw := strings.TrimSpace(c.Query("from"))
	toRaw := strings.TrimSpace(c.Query("to"))
	sinceRaw := strings.TrimSpace(c.Query("since"))

	clauses := []string{"user_id = $1"}
	args := []any{uid}

	if !includeDeleted {
		clauses = append(clauses, "deleted_at IS NULL")
	}
	if fromRaw != "" {
		t, err := parseTimeFilter(fromRaw, false)
		if err != nil {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_from", "صيغة from غير صالحة")
		}
		args = append(args, t)
		clauses = append(clauses, fmt.Sprintf("spent_at >= $%d", len(args)))
	}
	if toRaw != "" {
		t, err := parseTimeFilter(toRaw, true)
		if err != nil {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_to", "صيغة to غير صالحة")
		}
		args = append(args, t)
		clauses = append(clauses, fmt.Sprintf("spent_at <= $%d", len(args)))
	}
	if sinceRaw != "" {
		t, err := parseTimeFilter(sinceRaw, false)
		if err != nil {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_since", "صيغة since غير صالحة")
		}
		args = append(args, t)
		clauses = append(clauses, fmt.Sprintf("updated_at >= $%d", len(args)))
	}

	sql := `SELECT id, client_id::text, title, category, amount, note, spent_at, created_at, updated_at, deleted_at
	        FROM expenses
	        WHERE ` + strings.Join(clauses, " AND ") + `
	        ORDER BY spent_at DESC, id DESC`

	rows, err := h.Pool.Query(c.Context(), sql, args...)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر جلب المصاريف")
	}
	defer rows.Close()

	out := make([]ExpenseDTO, 0)
	for rows.Next() {
		var e ExpenseDTO
		if err := rows.Scan(&e.ID, &e.ClientID, &e.Title, &e.Category, &e.Amount, &e.Note, &e.SpentAt, &e.CreatedAt, &e.UpdatedAt, &e.DeletedAt); err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "scan_error", "تعذر قراءة المصاريف")
		}
		out = append(out, e)
	}
	return middleware.OK(c, fiber.Map{"expenses": out})
}

// Upsert handles POST /api/v2/expenses (idempotent on user_id, client_id).
func (h *Handler) Upsert(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	var req struct {
		ClientID string     `json:"client_id"`
		Title    string     `json:"title"`
		Category *string    `json:"category"`
		Amount   int64      `json:"amount"`
		Note     *string    `json:"note"`
		SpentAt  *time.Time `json:"spent_at"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الطلب غير صالحة")
	}

	clientUUID, err := uuid.Parse(strings.TrimSpace(req.ClientID))
	if err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_client_id", "معرف المصروف client_id يجب أن يكون UUID صالحاً")
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return middleware.Fail(c, fiber.StatusBadRequest, "validation_error", "عنوان المصروف مطلوب")
	}
	if req.Amount < 0 {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_amount", "مبلغ المصروف لا يمكن أن يكون سالباً")
	}
	spentAt := time.Now().UTC()
	if req.SpentAt != nil && !req.SpentAt.IsZero() {
		spentAt = req.SpentAt.UTC()
	}

	var e ExpenseDTO
	var inserted bool
	err = h.Pool.QueryRow(c.Context(),
		`INSERT INTO expenses (client_id, user_id, title, category, amount, note, spent_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		 ON CONFLICT (user_id, client_id) DO UPDATE SET
		     title = EXCLUDED.title,
		     category = EXCLUDED.category,
		     amount = EXCLUDED.amount,
		     note = EXCLUDED.note,
		     spent_at = EXCLUDED.spent_at,
		     updated_at = NOW()
		 RETURNING id, client_id::text, title, category, amount, note, spent_at, created_at, updated_at, deleted_at, (xmax = 0) AS inserted`,
		clientUUID, uid, title, trimOpt(req.Category), req.Amount, trimOpt(req.Note), spentAt,
	).Scan(&e.ID, &e.ClientID, &e.Title, &e.Category, &e.Amount, &e.Note, &e.SpentAt, &e.CreatedAt, &e.UpdatedAt, &e.DeletedAt, &inserted)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حفظ المصروف")
	}

	if inserted {
		return middleware.Created(c, fiber.Map{"expense": e})
	}
	return middleware.OK(c, fiber.Map{"expense": e})
}

// SoftDelete handles DELETE /api/v2/expenses/:client_id.
func (h *Handler) SoftDelete(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	clientUUID, err := uuid.Parse(strings.TrimSpace(c.Params("client_id")))
	if err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_client_id", "معرف المصروف غير صالح")
	}

	var deletedAt time.Time
	err = h.Pool.QueryRow(c.Context(),
		`UPDATE expenses
		 SET deleted_at = NOW(), updated_at = NOW()
		 WHERE user_id = $1 AND client_id = $2 AND deleted_at IS NULL
		 RETURNING deleted_at`,
		uid, clientUUID,
	).Scan(&deletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return middleware.Fail(c, fiber.StatusNotFound, "expense_not_found", "المصروف غير موجود")
	}
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر أرشفة المصروف")
	}
	return middleware.OK(c, fiber.Map{
		"client_id":  clientUUID.String(),
		"deleted_at": deletedAt,
	})
}

// Summary handles GET /api/v2/ledger/summary?from=&to=.
// Defaults to the current Asia/Baghdad day when from/to are omitted (pass ?all=true for all-time).
func (h *Handler) Summary(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	fromRaw := strings.TrimSpace(c.Query("from"))
	toRaw := strings.TrimSpace(c.Query("to"))
	allTime := strings.EqualFold(strings.TrimSpace(c.Query("all")), "true")

	saleClauses := []string{"user_id = $1", "deleted_at IS NULL"}
	expClauses := []string{"user_id = $1", "deleted_at IS NULL"}
	saleArgs := []any{uid}
	expArgs := []any{uid}

	if !allTime {
		var fromT, toT time.Time
		var err error
		if fromRaw == "" && toRaw == "" {
			now := time.Now().In(baghdadLocation())
			fromT = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).UTC()
			toT = time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 999999999, now.Location()).UTC()
		} else {
			if fromRaw != "" {
				fromT, err = parseTimeFilter(fromRaw, false)
				if err != nil {
					return middleware.Fail(c, fiber.StatusBadRequest, "invalid_from", "صيغة from غير صالحة")
				}
			}
			if toRaw != "" {
				toT, err = parseTimeFilter(toRaw, true)
				if err != nil {
					return middleware.Fail(c, fiber.StatusBadRequest, "invalid_to", "صيغة to غير صالحة")
				}
			}
		}
		if !fromT.IsZero() {
			saleArgs = append(saleArgs, fromT)
			saleClauses = append(saleClauses, fmt.Sprintf("sold_at >= $%d", len(saleArgs)))
			expArgs = append(expArgs, fromT)
			expClauses = append(expClauses, fmt.Sprintf("spent_at >= $%d", len(expArgs)))
		}
		if !toT.IsZero() {
			saleArgs = append(saleArgs, toT)
			saleClauses = append(saleClauses, fmt.Sprintf("sold_at <= $%d", len(saleArgs)))
			expArgs = append(expArgs, toT)
			expClauses = append(expClauses, fmt.Sprintf("spent_at <= $%d", len(expArgs)))
		}
	}

	var (
		simProfit          int64
		cardProfit         int64
		totalCashDelta     int64
		pendingCommissions int64
		simSalesCount      int64
		cardSalesCount     int64
		totalExpenses      int64
		inStockCount       int64
	)

	if err := h.Pool.QueryRow(c.Context(),
		`SELECT COALESCE(SUM(net_profit), 0),
		        COALESCE(SUM(cash_delta), 0),
		        COALESCE(SUM(carrier_bonus + carrier_commission), 0),
		        COUNT(*)
		 FROM sim_sales
		 WHERE `+strings.Join(saleClauses, " AND "),
		saleArgs...,
	).Scan(&simProfit, &totalCashDelta, &pendingCommissions, &simSalesCount); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حساب ملخص المبيعات")
	}

	if err := h.Pool.QueryRow(c.Context(),
		`SELECT COALESCE(SUM(profit_amount), 0),
		        COUNT(*)
		 FROM credit_sales
		 WHERE `+strings.Join(saleClauses, " AND "),
		saleArgs...,
	).Scan(&cardProfit, &cardSalesCount); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حساب أرباح البطاقات")
	}

	if err := h.Pool.QueryRow(c.Context(),
		`SELECT COALESCE(SUM(amount), 0)
		 FROM expenses
		 WHERE `+strings.Join(expClauses, " AND "),
		expArgs...,
	).Scan(&totalExpenses); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حساب إجمالي المصاريف")
	}

	if err := h.Pool.QueryRow(c.Context(),
		`SELECT COUNT(*) FROM sim_inventory WHERE user_id = $1 AND status = 'in_stock' AND deleted_at IS NULL`,
		uid,
	).Scan(&inStockCount); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حساب المخزون المتاح")
	}

	grossProfit := simProfit + cardProfit

	return middleware.OK(c, fiber.Map{
		"gross_profit":        grossProfit,
		"sim_profit":          simProfit,
		"card_profit":         cardProfit,
		"total_expenses":      totalExpenses,
		"net_profit":          grossProfit - totalExpenses,
		"cash_in_drawer":      totalCashDelta - totalExpenses,
		"pending_commissions": pendingCommissions,
		"sim_sales_count":     simSalesCount,
		"card_sales_count":    cardSalesCount,
		"in_stock_sims_count": inStockCount,
	})
}
