package wallet

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"venus_backend/internal/middleware"
)

// Handler serves /api/v2/wallet endpoints.
type Handler struct {
	Pool *pgxpool.Pool
}

// TransactionDTO is the immutable wallet ledger entry representation.
type TransactionDTO struct {
	ID            int64     `json:"id"`
	ClientID      string    `json:"client_id"`
	TxType        string    `json:"tx_type"`
	Amount        int64     `json:"amount"`
	BalanceBefore int64     `json:"balance_before"`
	BalanceAfter  int64     `json:"balance_after"`
	RefType       *string   `json:"ref_type,omitempty"`
	RefID         *string   `json:"ref_id,omitempty"`
	Note          *string   `json:"note,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

func baghdadStartOfTodayUTC() time.Time {
	loc, err := time.LoadLocation("Asia/Baghdad")
	if err != nil {
		loc = time.FixedZone("UTC+3", 3*3600)
	}
	now := time.Now().In(loc)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc).UTC()
}

// Summary handles GET /api/v2/wallet?limit=&offset=.
func (h *Handler) Summary(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	var balance int64
	if err := h.Pool.QueryRow(c.Context(),
		`SELECT wallet_balance FROM users WHERE id = $1 AND deleted_at IS NULL`,
		uid,
	).Scan(&balance); err != nil {
		return middleware.Fail(c, fiber.StatusNotFound, "user_not_found", "المستخدم غير موجود")
	}

	todayStart := baghdadStartOfTodayUTC()
	var todayIn, todayOut int64
	if err := h.Pool.QueryRow(c.Context(),
		`SELECT
			COALESCE(SUM(CASE WHEN balance_after > balance_before THEN amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN balance_after < balance_before THEN amount ELSE 0 END), 0)
		 FROM wallet_transactions
		 WHERE user_id = $1 AND deleted_at IS NULL AND created_at >= $2`,
		uid, todayStart,
	).Scan(&todayIn, &todayOut); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حساب حركة المحفظة اليومية")
	}

	rows, err := h.Pool.Query(c.Context(),
		`SELECT id, client_id::text, tx_type, amount, balance_before, balance_after, ref_type, ref_id, note, created_at
		 FROM wallet_transactions
		 WHERE user_id = $1 AND deleted_at IS NULL
		 ORDER BY created_at DESC, id DESC
		 LIMIT $2 OFFSET $3`,
		uid, limit, offset,
	)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر جلب سجل المحفظة")
	}
	defer rows.Close()

	txs := make([]TransactionDTO, 0)
	for rows.Next() {
		var t TransactionDTO
		if err := rows.Scan(
			&t.ID, &t.ClientID, &t.TxType, &t.Amount,
			&t.BalanceBefore, &t.BalanceAfter, &t.RefType,
			&t.RefID, &t.Note, &t.CreatedAt,
		); err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "scan_error", "تعذر قراءة سجل المحفظة")
		}
		txs = append(txs, t)
	}

	return middleware.OK(c, fiber.Map{
		"wallet_balance": balance,
		"today_in":       todayIn,
		"today_out":      todayOut,
		"transactions":   txs,
	})
}
