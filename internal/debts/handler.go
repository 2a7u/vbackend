package debts

import (
	"context"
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

// Handler serves /api/v2/debts endpoints with idempotent UUID upserts,
// atomic FOR UPDATE payment transactions, and soft-delete only.
type Handler struct {
	Pool *pgxpool.Pool
}

// PaymentDTO is the canonical JSON shape of a debt payment.
type PaymentDTO struct {
	ID        int64      `json:"id"`
	ClientID  string     `json:"client_id"`
	DebtID    int64      `json:"debt_id"`
	Amount    int64      `json:"amount"`
	Note      *string    `json:"note,omitempty"`
	PaidAt    time.Time  `json:"paid_at"`
	CreatedAt time.Time  `json:"created_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

// DebtDTO is the canonical JSON shape of a debt contract.
type DebtDTO struct {
	ID                int64        `json:"id"`
	ClientID          string       `json:"client_id"`
	CustomerName      string       `json:"customer_name"`
	CustomerPhone     *string      `json:"customer_phone,omitempty"`
	ItemTitle         string       `json:"item_title"`
	Notes             *string      `json:"notes,omitempty"`
	TotalAmount       int64        `json:"total_amount"`
	PaidAmount        int64        `json:"paid_amount"`
	RemainingAmount   int64        `json:"remaining_amount"`
	InstallmentAmount int64        `json:"installment_amount"`
	DueDate           *string      `json:"due_date,omitempty"`
	Status            string       `json:"status"`
	CreatedAt         time.Time    `json:"created_at"`
	UpdatedAt         time.Time    `json:"updated_at"`
	DeletedAt         *time.Time   `json:"deleted_at,omitempty"`
	Payments          []PaymentDTO `json:"payments"`
}

func formatDatePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format("2006-01-02")
	return &s
}

func parseDateOpt(raw *string) (*time.Time, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	s := strings.TrimSpace(*raw)
	for _, layout := range []string{"2006-01-02", time.RFC3339, time.RFC3339Nano} {
		if t, err := time.Parse(layout, s); err == nil {
			d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
			return &d, nil
		}
	}
	return nil, fmt.Errorf("invalid date format")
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

func computeStatus(paid, total int64) string {
	if paid >= total {
		return "paid"
	}
	return "active"
}

func computeRemaining(total, paid int64) int64 {
	if paid >= total {
		return 0
	}
	return total - paid
}

func loadDebtByID(ctx context.Context, q interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}, uid, debtID int64) (DebtDTO, error) {
	var d DebtDTO
	var due *time.Time
	err := q.QueryRow(ctx,
		`SELECT id, client_id::text, customer_name, customer_phone, item_title, notes,
		        total_amount, paid_amount, installment_amount, due_date, status,
		        created_at, updated_at, deleted_at
		 FROM debts
		 WHERE id = $1 AND user_id = $2`,
		debtID, uid,
	).Scan(
		&d.ID, &d.ClientID, &d.CustomerName, &d.CustomerPhone, &d.ItemTitle, &d.Notes,
		&d.TotalAmount, &d.PaidAmount, &d.InstallmentAmount, &due, &d.Status,
		&d.CreatedAt, &d.UpdatedAt, &d.DeletedAt,
	)
	if err != nil {
		return d, err
	}
	d.DueDate = formatDatePtr(due)
	d.RemainingAmount = computeRemaining(d.TotalAmount, d.PaidAmount)
	d.Payments = make([]PaymentDTO, 0)

	rows, err := q.Query(ctx,
		`SELECT id, client_id::text, debt_id, amount, note, paid_at, created_at, deleted_at
		 FROM debt_payments
		 WHERE debt_id = $1 AND user_id = $2 AND deleted_at IS NULL
		 ORDER BY paid_at DESC, id DESC`,
		debtID, uid,
	)
	if err != nil {
		return d, err
	}
	defer rows.Close()
	for rows.Next() {
		var p PaymentDTO
		if err := rows.Scan(&p.ID, &p.ClientID, &p.DebtID, &p.Amount, &p.Note, &p.PaidAt, &p.CreatedAt, &p.DeletedAt); err != nil {
			return d, err
		}
		d.Payments = append(d.Payments, p)
	}
	return d, rows.Err()
}

// List handles GET /api/v2/debts?include_deleted=true&since=<RFC3339>.
func (h *Handler) List(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	includeDeleted := strings.EqualFold(strings.TrimSpace(c.Query("include_deleted")), "true")
	sinceRaw := strings.TrimSpace(c.Query("since"))

	clauses := []string{"user_id = $1"}
	args := []any{uid}

	if !includeDeleted {
		clauses = append(clauses, "deleted_at IS NULL")
	}
	if sinceRaw != "" {
		sinceTime, err := time.Parse(time.RFC3339Nano, sinceRaw)
		if err != nil {
			sinceTime, err = time.Parse(time.RFC3339, sinceRaw)
			if err != nil {
				return middleware.Fail(c, fiber.StatusBadRequest, "invalid_since", "صيغة since غير صالحة (استخدم RFC3339)")
			}
		}
		args = append(args, sinceTime.UTC())
		clauses = append(clauses, fmt.Sprintf("updated_at >= $%d", len(args)))
	}

	sql := `SELECT id, client_id::text, customer_name, customer_phone, item_title, notes,
	               total_amount, paid_amount, installment_amount, due_date, status,
	               created_at, updated_at, deleted_at
	        FROM debts
	        WHERE ` + strings.Join(clauses, " AND ") + `
	        ORDER BY updated_at DESC, id DESC`

	rows, err := h.Pool.Query(c.Context(), sql, args...)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر جلب قائمة الديون")
	}
	defer rows.Close()

	debts := make([]DebtDTO, 0)
	debtIDs := make([]int64, 0)
	indexByID := make(map[int64]int)

	for rows.Next() {
		var d DebtDTO
		var due *time.Time
		if err := rows.Scan(
			&d.ID, &d.ClientID, &d.CustomerName, &d.CustomerPhone, &d.ItemTitle, &d.Notes,
			&d.TotalAmount, &d.PaidAmount, &d.InstallmentAmount, &due, &d.Status,
			&d.CreatedAt, &d.UpdatedAt, &d.DeletedAt,
		); err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "scan_error", "تعذر قراءة بيانات الديون")
		}
		d.DueDate = formatDatePtr(due)
		d.RemainingAmount = computeRemaining(d.TotalAmount, d.PaidAmount)
		d.Payments = make([]PaymentDTO, 0)
		indexByID[d.ID] = len(debts)
		debtIDs = append(debtIDs, d.ID)
		debts = append(debts, d)
	}
	if err := rows.Err(); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر إكمال قراءة الديون")
	}

	if len(debtIDs) > 0 {
		pRows, err := h.Pool.Query(c.Context(),
			`SELECT id, client_id::text, debt_id, amount, note, paid_at, created_at, deleted_at
			 FROM debt_payments
			 WHERE user_id = $1 AND debt_id = ANY($2::bigint[]) AND deleted_at IS NULL
			 ORDER BY paid_at DESC, id DESC`,
			uid, debtIDs,
		)
		if err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر جلب سجل الدفعات")
		}
		defer pRows.Close()
		for pRows.Next() {
			var p PaymentDTO
			if err := pRows.Scan(&p.ID, &p.ClientID, &p.DebtID, &p.Amount, &p.Note, &p.PaidAt, &p.CreatedAt, &p.DeletedAt); err != nil {
				return middleware.Fail(c, fiber.StatusInternalServerError, "scan_error", "تعذر قراءة الدفعات")
			}
			if idx, ok := indexByID[p.DebtID]; ok {
				debts[idx].Payments = append(debts[idx].Payments, p)
			}
		}
	}

	return middleware.OK(c, fiber.Map{"debts": debts})
}

// Upsert handles POST /api/v2/debts with strict idempotency on (user_id, client_id).
// On retry, existing server paid_amount/payments are preserved intact.
func (h *Handler) Upsert(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	var req struct {
		ClientID          string  `json:"client_id"`
		CustomerName      string  `json:"customer_name"`
		CustomerPhone     *string `json:"customer_phone"`
		ItemTitle         string  `json:"item_title"`
		Notes             *string `json:"notes"`
		TotalAmount       int64   `json:"total_amount"`
		DownPayment       int64   `json:"down_payment"`
		PaidAmount        int64   `json:"paid_amount"`
		InstallmentAmount int64   `json:"installment_amount"`
		DueDate           *string `json:"due_date"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الطلب غير صالحة")
	}

	clientUUID, err := uuid.Parse(strings.TrimSpace(req.ClientID))
	if err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_client_id", "معرف العملية client_id يجب أن يكون UUID صالحاً")
	}
	customerName := strings.TrimSpace(req.CustomerName)
	itemTitle := strings.TrimSpace(req.ItemTitle)
	if customerName == "" || itemTitle == "" {
		return middleware.Fail(c, fiber.StatusBadRequest, "validation_error", "اسم العميل ووصف المادة مطلوبان")
	}
	if req.TotalAmount <= 0 {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_amount", "المبلغ الإجمالي يجب أن يكون أكبر من صفر")
	}
	if req.InstallmentAmount < 0 {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_installment", "قيمة القسط لا يمكن أن تكون سالبة")
	}
	initialPaid := req.DownPayment
	if initialPaid == 0 && req.PaidAmount > 0 {
		initialPaid = req.PaidAmount
	}
	if initialPaid < 0 || initialPaid > req.TotalAmount {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_down_payment", "الدفعة المقدمة يجب أن تكون بين 0 والمبلغ الإجمالي")
	}
	dueDate, err := parseDateOpt(req.DueDate)
	if err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_due_date", "صيغة تاريخ الاستحقاق غير صالحة (YYYY-MM-DD)")
	}

	tx, err := h.Pool.Begin(c.Context())
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر بدء المعاملة")
	}
	defer func() { _ = tx.Rollback(c.Context()) }()

	var debtID int64
	var inserted bool
	err = tx.QueryRow(c.Context(),
		`INSERT INTO debts (
			client_id, user_id, customer_name, customer_phone, item_title, notes,
			total_amount, paid_amount, installment_amount, due_date, status, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, 0, $8, $9, 'active', NOW())
		ON CONFLICT (user_id, client_id) DO UPDATE SET
			customer_name = EXCLUDED.customer_name,
			customer_phone = EXCLUDED.customer_phone,
			item_title = EXCLUDED.item_title,
			notes = EXCLUDED.notes,
			total_amount = EXCLUDED.total_amount,
			installment_amount = EXCLUDED.installment_amount,
			due_date = EXCLUDED.due_date,
			updated_at = NOW()
		RETURNING id, (xmax = 0) AS inserted`,
		clientUUID, uid, customerName, trimOpt(req.CustomerPhone), itemTitle, trimOpt(req.Notes),
		req.TotalAmount, req.InstallmentAmount, dueDate,
	).Scan(&debtID, &inserted)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حفظ عقد الدين")
	}

	// Maintain invariant: debts.paid_amount == SUM(debt_payments.amount WHERE deleted_at IS NULL)
	if inserted && initialPaid > 0 {
		initPaymentUUID := uuid.NewSHA1(uuid.NameSpaceOID, []byte("init:"+clientUUID.String()))
		note := "دفعة مقدمة"
		if _, err := tx.Exec(c.Context(),
			`INSERT INTO debt_payments (client_id, debt_id, user_id, amount, note, paid_at)
			 VALUES ($1, $2, $3, $4, $5, NOW())
			 ON CONFLICT (user_id, client_id) DO NOTHING`,
			initPaymentUUID, debtID, uid, initialPaid, note,
		); err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تسجيل الدفعة المقدمة")
		}
	}

	var totalPaid int64
	if err := tx.QueryRow(c.Context(),
		`SELECT COALESCE(SUM(amount), 0) FROM debt_payments
		 WHERE debt_id = $1 AND user_id = $2 AND deleted_at IS NULL`,
		debtID, uid,
	).Scan(&totalPaid); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر احتساب إجمالي المدفوعات")
	}

	newStatus := computeStatus(totalPaid, req.TotalAmount)
	if _, err := tx.Exec(c.Context(),
		`UPDATE debts SET paid_amount = $1, status = $2, updated_at = NOW() WHERE id = $3 AND user_id = $4`,
		totalPaid, newStatus, debtID, uid,
	); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تحديث حالة العقد")
	}

	dto, err := loadDebtByID(c.Context(), tx, uid, debtID)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر قراءة العقد المحفوظ")
	}

	if err := tx.Commit(c.Context()); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "commit_error", "تعذر تأكيد الحفظ")
	}

	if inserted {
		return middleware.Created(c, fiber.Map{"debt": dto})
	}
	return middleware.OK(c, fiber.Map{"debt": dto})
}

// Update handles PUT /api/v2/debts/:client_id.
func (h *Handler) Update(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	clientUUID, err := uuid.Parse(strings.TrimSpace(c.Params("client_id")))
	if err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_client_id", "معرف العقد غير صالح")
	}

	var req struct {
		CustomerName      *string `json:"customer_name"`
		CustomerPhone     *string `json:"customer_phone"`
		ItemTitle         *string `json:"item_title"`
		Notes             *string `json:"notes"`
		TotalAmount       *int64  `json:"total_amount"`
		InstallmentAmount *int64  `json:"installment_amount"`
		DueDate           *string `json:"due_date"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الطلب غير صالحة")
	}

	tx, err := h.Pool.Begin(c.Context())
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر بدء المعاملة")
	}
	defer func() { _ = tx.Rollback(c.Context()) }()

	var (
		debtID            int64
		customerName      string
		customerPhone     *string
		itemTitle         string
		notes             *string
		totalAmount       int64
		paidAmount        int64
		installmentAmount int64
		dueDate           *time.Time
	)
	err = tx.QueryRow(c.Context(),
		`SELECT id, customer_name, customer_phone, item_title, notes, total_amount, paid_amount, installment_amount, due_date
		 FROM debts
		 WHERE user_id = $1 AND client_id = $2 AND deleted_at IS NULL
		 FOR UPDATE`,
		uid, clientUUID,
	).Scan(&debtID, &customerName, &customerPhone, &itemTitle, &notes, &totalAmount, &paidAmount, &installmentAmount, &dueDate)
	if errors.Is(err, pgx.ErrNoRows) {
		return middleware.Fail(c, fiber.StatusNotFound, "debt_not_found", "عقد الدين غير موجود")
	}
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر جلب عقد الدين")
	}

	if req.CustomerName != nil {
		v := strings.TrimSpace(*req.CustomerName)
		if v == "" {
			return middleware.Fail(c, fiber.StatusBadRequest, "validation_error", "اسم العميل لا يمكن أن يكون فارغاً")
		}
		customerName = v
	}
	if req.CustomerPhone != nil {
		customerPhone = trimOpt(req.CustomerPhone)
	}
	if req.ItemTitle != nil {
		v := strings.TrimSpace(*req.ItemTitle)
		if v == "" {
			return middleware.Fail(c, fiber.StatusBadRequest, "validation_error", "وصف المادة لا يمكن أن يكون فارغاً")
		}
		itemTitle = v
	}
	if req.Notes != nil {
		notes = trimOpt(req.Notes)
	}
	if req.TotalAmount != nil {
		if *req.TotalAmount <= 0 {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_amount", "المبلغ الإجمالي يجب أن يكون أكبر من صفر")
		}
		totalAmount = *req.TotalAmount
	}
	if req.InstallmentAmount != nil {
		if *req.InstallmentAmount < 0 {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_installment", "قيمة القسط لا يمكن أن تكون سالبة")
		}
		installmentAmount = *req.InstallmentAmount
	}
	if req.DueDate != nil {
		d, err := parseDateOpt(req.DueDate)
		if err != nil {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_due_date", "صيغة تاريخ الاستحقاق غير صالحة (YYYY-MM-DD)")
		}
		dueDate = d
	}

	status := computeStatus(paidAmount, totalAmount)
	if _, err := tx.Exec(c.Context(),
		`UPDATE debts
		 SET customer_name = $1, customer_phone = $2, item_title = $3, notes = $4,
		     total_amount = $5, installment_amount = $6, due_date = $7,
		     status = $8, updated_at = NOW()
		 WHERE id = $9 AND user_id = $10`,
		customerName, customerPhone, itemTitle, notes,
		totalAmount, installmentAmount, dueDate,
		status, debtID, uid,
	); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تحديث عقد الدين")
	}

	dto, err := loadDebtByID(c.Context(), tx, uid, debtID)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر قراءة العقد المحدّث")
	}
	if err := tx.Commit(c.Context()); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "commit_error", "تعذر تأكيد التحديث")
	}
	return middleware.OK(c, fiber.Map{"debt": dto})
}

// SoftDelete handles DELETE /api/v2/debts/:client_id.
// NEVER executes DELETE FROM — sets deleted_at = NOW() atomically.
func (h *Handler) SoftDelete(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	clientUUID, err := uuid.Parse(strings.TrimSpace(c.Params("client_id")))
	if err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_client_id", "معرف العقد غير صالح")
	}

	tx, err := h.Pool.Begin(c.Context())
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر بدء المعاملة")
	}
	defer func() { _ = tx.Rollback(c.Context()) }()

	var debtID int64
	var deletedAt time.Time
	err = tx.QueryRow(c.Context(),
		`UPDATE debts
		 SET deleted_at = NOW(), updated_at = NOW()
		 WHERE user_id = $1 AND client_id = $2 AND deleted_at IS NULL
		 RETURNING id, deleted_at`,
		uid, clientUUID,
	).Scan(&debtID, &deletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return middleware.Fail(c, fiber.StatusNotFound, "debt_not_found", "عقد الدين غير موجود")
	}
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حذف عقد الدين")
	}

	if _, err := tx.Exec(c.Context(),
		`UPDATE debt_payments SET deleted_at = NOW()
		 WHERE debt_id = $1 AND user_id = $2 AND deleted_at IS NULL`,
		debtID, uid,
	); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر أرشفة دفعات العقد")
	}

	if err := tx.Commit(c.Context()); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "commit_error", "تعذر تأكيد الحذف الآمن")
	}

	return middleware.OK(c, fiber.Map{
		"client_id":  clientUUID.String(),
		"deleted_at": deletedAt,
	})
}

// AddPayment handles POST /api/v2/debts/:client_id/payments atomically with FOR UPDATE.
func (h *Handler) AddPayment(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	debtUUID, err := uuid.Parse(strings.TrimSpace(c.Params("client_id")))
	if err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_client_id", "معرف العقد غير صالح")
	}

	var req struct {
		ClientID string     `json:"client_id"`
		Amount   int64      `json:"amount"`
		Note     *string    `json:"note"`
		PaidAt   *time.Time `json:"paid_at"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الطلب غير صالحة")
	}

	paymentUUID, err := uuid.Parse(strings.TrimSpace(req.ClientID))
	if err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_payment_client_id", "معرف الدفعة client_id يجب أن يكون UUID صالحاً")
	}
	if req.Amount <= 0 {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_amount", "مبلغ الدفعة يجب أن يكون أكبر من صفر")
	}
	paidAt := time.Now().UTC()
	if req.PaidAt != nil && !req.PaidAt.IsZero() {
		paidAt = req.PaidAt.UTC()
	}

	tx, err := h.Pool.Begin(c.Context())
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر بدء المعاملة")
	}
	defer func() { _ = tx.Rollback(c.Context()) }()

	var debtID, totalAmount int64
	err = tx.QueryRow(c.Context(),
		`SELECT id, total_amount FROM debts
		 WHERE user_id = $1 AND client_id = $2 AND deleted_at IS NULL
		 FOR UPDATE`,
		uid, debtUUID,
	).Scan(&debtID, &totalAmount)
	if errors.Is(err, pgx.ErrNoRows) {
		return middleware.Fail(c, fiber.StatusNotFound, "debt_not_found", "عقد الدين غير موجود")
	}
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر قفل عقد الدين")
	}

	// Idempotent insert on (user_id, client_id)
	_, err = tx.Exec(c.Context(),
		`INSERT INTO debt_payments (client_id, debt_id, user_id, amount, note, paid_at)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (user_id, client_id) DO NOTHING`,
		paymentUUID, debtID, uid, req.Amount, trimOpt(req.Note), paidAt,
	)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تسجيل الدفعة")
	}

	var p PaymentDTO
	if err := tx.QueryRow(c.Context(),
		`SELECT id, client_id::text, debt_id, amount, note, paid_at, created_at, deleted_at
		 FROM debt_payments
		 WHERE user_id = $1 AND client_id = $2`,
		uid, paymentUUID,
	).Scan(&p.ID, &p.ClientID, &p.DebtID, &p.Amount, &p.Note, &p.PaidAt, &p.CreatedAt, &p.DeletedAt); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر قراءة الدفعة المسجلة")
	}

	var totalPaid int64
	if err := tx.QueryRow(c.Context(),
		`SELECT COALESCE(SUM(amount), 0) FROM debt_payments
		 WHERE debt_id = $1 AND user_id = $2 AND deleted_at IS NULL`,
		debtID, uid,
	).Scan(&totalPaid); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر إعادة احتساب المدفوعات")
	}

	newStatus := computeStatus(totalPaid, totalAmount)
	if _, err := tx.Exec(c.Context(),
		`UPDATE debts SET paid_amount = $1, status = $2, updated_at = NOW()
		 WHERE id = $3 AND user_id = $4`,
		totalPaid, newStatus, debtID, uid,
	); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تحديث رصيد الدين")
	}

	debtDTO, err := loadDebtByID(c.Context(), tx, uid, debtID)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر قراءة العقد بعد السداد")
	}
	if err := tx.Commit(c.Context()); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "commit_error", "تعذر تأكيد الدفعة")
	}

	return middleware.Created(c, fiber.Map{
		"debt":    debtDTO,
		"payment": p,
	})
}

// ListPayments handles GET /api/v2/debts/:client_id/payments.
func (h *Handler) ListPayments(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	debtUUID, err := uuid.Parse(strings.TrimSpace(c.Params("client_id")))
	if err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_client_id", "معرف العقد غير صالح")
	}

	var debtID int64
	err = h.Pool.QueryRow(c.Context(),
		`SELECT id FROM debts WHERE user_id = $1 AND client_id = $2`,
		uid, debtUUID,
	).Scan(&debtID)
	if errors.Is(err, pgx.ErrNoRows) {
		return middleware.Fail(c, fiber.StatusNotFound, "debt_not_found", "عقد الدين غير موجود")
	}
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر التحقق من العقد")
	}

	rows, err := h.Pool.Query(c.Context(),
		`SELECT id, client_id::text, debt_id, amount, note, paid_at, created_at, deleted_at
		 FROM debt_payments
		 WHERE debt_id = $1 AND user_id = $2 AND deleted_at IS NULL
		 ORDER BY paid_at DESC, id DESC`,
		debtID, uid,
	)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر جلب الدفعات")
	}
	defer rows.Close()

	payments := make([]PaymentDTO, 0)
	for rows.Next() {
		var p PaymentDTO
		if err := rows.Scan(&p.ID, &p.ClientID, &p.DebtID, &p.Amount, &p.Note, &p.PaidAt, &p.CreatedAt, &p.DeletedAt); err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "scan_error", "تعذر قراءة الدفعة")
		}
		payments = append(payments, p)
	}
	return middleware.OK(c, fiber.Map{"payments": payments})
}
