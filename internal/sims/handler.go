package sims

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

// Handler serves /api/v2/sims endpoints with idempotent UUID upserts,
// atomic FOR UPDATE stock linkage, and soft-delete only.
type Handler struct {
	Pool *pgxpool.Pool
}

// InventoryDTO is the canonical JSON representation of a SIM inventory row.
type InventoryDTO struct {
	ID             int64      `json:"id"`
	ClientID       string     `json:"client_id"`
	Carrier        string     `json:"carrier"`
	ICCID          string     `json:"iccid"`
	PhoneNumber    *string    `json:"phone_number,omitempty"`
	BatchName      *string    `json:"batch_name,omitempty"`
	CostPrice      int64      `json:"cost_price"`
	ExpectedBonus  int64      `json:"expected_bonus"`
	SuggestedPrice int64      `json:"suggested_price"`
	Status         string     `json:"status"`
	SoldAt         *time.Time `json:"sold_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"deleted_at,omitempty"`
}

// SaleDTO is the canonical JSON representation of a SIM sale record.
type SaleDTO struct {
	ID                int64      `json:"id"`
	ClientID          string     `json:"client_id"`
	SimInventoryID    *int64     `json:"sim_inventory_id,omitempty"`
	Carrier           string     `json:"carrier"`
	BundleName        string     `json:"bundle_name"`
	ICCID             string     `json:"iccid"`
	SimCost           int64      `json:"sim_cost"`
	CreditLoaded      int64      `json:"credit_loaded"`
	CarrierBonus      int64      `json:"carrier_bonus"`
	CarrierCommission int64      `json:"carrier_commission"`
	SalePrice         int64      `json:"sale_price"`
	NetProfit         int64      `json:"net_profit"`
	CashDelta         int64      `json:"cash_delta"`
	CustomerName      *string    `json:"customer_name,omitempty"`
	CustomerPhone     *string    `json:"customer_phone,omitempty"`
	Note              *string    `json:"note,omitempty"`
	SoldAt            time.Time  `json:"sold_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	DeletedAt         *time.Time `json:"deleted_at,omitempty"`
}

func isValidCarrier(c string) bool {
	return c == "zain" || c == "asiacell" || c == "korek"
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

// ListInventory handles GET /api/v2/sims/inventory.
func (h *Handler) ListInventory(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	includeDeleted := strings.EqualFold(strings.TrimSpace(c.Query("include_deleted")), "true")
	carrier := strings.ToLower(strings.TrimSpace(c.Query("carrier")))
	status := strings.ToLower(strings.TrimSpace(c.Query("status")))
	sinceRaw := strings.TrimSpace(c.Query("since"))

	clauses := []string{"user_id = $1"}
	args := []any{uid}

	if !includeDeleted {
		clauses = append(clauses, "deleted_at IS NULL")
	}
	if carrier != "" {
		if !isValidCarrier(carrier) {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_carrier", "شركة الاتصالات غير صالحة (zain/asiacell/korek)")
		}
		args = append(args, carrier)
		clauses = append(clauses, fmt.Sprintf("carrier = $%d", len(args)))
	}
	if status != "" {
		if status != "in_stock" && status != "sold" && status != "void" {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_status", "حالة الشريحة غير صالحة")
		}
		args = append(args, status)
		clauses = append(clauses, fmt.Sprintf("status = $%d", len(args)))
	}
	if sinceRaw != "" {
		sinceTime, err := parseTimeFilter(sinceRaw, false)
		if err != nil {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_since", "صيغة since غير صالحة (استخدم RFC3339)")
		}
		args = append(args, sinceTime)
		clauses = append(clauses, fmt.Sprintf("updated_at >= $%d", len(args)))
	}

	sql := `SELECT id, client_id::text, carrier, iccid, phone_number, batch_name,
	               cost_price, expected_bonus, suggested_price, status,
	               sold_at, created_at, updated_at, deleted_at
	        FROM sim_inventory
	        WHERE ` + strings.Join(clauses, " AND ") + `
	        ORDER BY updated_at DESC, id DESC`

	rows, err := h.Pool.Query(c.Context(), sql, args...)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر جلب مخزون الشرائح")
	}
	defer rows.Close()

	items := make([]InventoryDTO, 0)
	for rows.Next() {
		var it InventoryDTO
		if err := rows.Scan(
			&it.ID, &it.ClientID, &it.Carrier, &it.ICCID, &it.PhoneNumber, &it.BatchName,
			&it.CostPrice, &it.ExpectedBonus, &it.SuggestedPrice, &it.Status,
			&it.SoldAt, &it.CreatedAt, &it.UpdatedAt, &it.DeletedAt,
		); err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "scan_error", "تعذر قراءة بيانات المخزون")
		}
		items = append(items, it)
	}
	return middleware.OK(c, fiber.Map{"items": items})
}

// BatchRestock handles POST /api/v2/sims/inventory/batch.
// Idempotent on (user_id, client_id); active ICCID duplicates are returned gracefully in `duplicates`.
func (h *Handler) BatchRestock(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	var req struct {
		Items []struct {
			ClientID       string  `json:"client_id"`
			Carrier        string  `json:"carrier"`
			ICCID          string  `json:"iccid"`
			PhoneNumber    *string `json:"phone_number"`
			BatchName      *string `json:"batch_name"`
			CostPrice      int64   `json:"cost_price"`
			ExpectedBonus  int64   `json:"expected_bonus"`
			SuggestedPrice int64   `json:"suggested_price"`
		} `json:"items"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الطلب غير صالحة")
	}
	if len(req.Items) == 0 {
		return middleware.Fail(c, fiber.StatusBadRequest, "empty_batch", "يرجى إدخال شريحة واحدة على الأقل")
	}

	tx, err := h.Pool.Begin(c.Context())
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر بدء المعاملة")
	}
	defer func() { _ = tx.Rollback(c.Context()) }()

	saved := make([]InventoryDTO, 0, len(req.Items))
	duplicates := make([]string, 0)

	for _, raw := range req.Items {
		clientUUID, err := uuid.Parse(strings.TrimSpace(raw.ClientID))
		if err != nil {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_client_id", "معرف الشريحة client_id يجب أن يكون UUID صالحاً")
		}
		carrier := strings.ToLower(strings.TrimSpace(raw.Carrier))
		if !isValidCarrier(carrier) {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_carrier", "شركة الاتصالات غير صالحة (zain/asiacell/korek)")
		}
		iccid := strings.TrimSpace(raw.ICCID)
		if iccid == "" {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_iccid", "رقم الشريحة ICCID مطلوب")
		}
		if raw.CostPrice < 0 || raw.ExpectedBonus < 0 || raw.SuggestedPrice < 0 {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_price", "الأسعار لا يمكن أن تكون سالبة")
		}

		// 1. Check idempotent client_id match first.
		var existingByClient InventoryDTO
		err = tx.QueryRow(c.Context(),
			`SELECT id, client_id::text, carrier, iccid, phone_number, batch_name,
			        cost_price, expected_bonus, suggested_price, status,
			        sold_at, created_at, updated_at, deleted_at
			 FROM sim_inventory
			 WHERE user_id = $1 AND client_id = $2`,
			uid, clientUUID,
		).Scan(
			&existingByClient.ID, &existingByClient.ClientID, &existingByClient.Carrier,
			&existingByClient.ICCID, &existingByClient.PhoneNumber, &existingByClient.BatchName,
			&existingByClient.CostPrice, &existingByClient.ExpectedBonus, &existingByClient.SuggestedPrice,
			&existingByClient.Status, &existingByClient.SoldAt, &existingByClient.CreatedAt,
			&existingByClient.UpdatedAt, &existingByClient.DeletedAt,
		)
		if err == nil {
			// Idempotent retry: update editable metadata safely without altering status/sold_at.
			if err := tx.QueryRow(c.Context(),
				`UPDATE sim_inventory
				 SET carrier = $1, phone_number = $2, batch_name = $3,
				     cost_price = $4, expected_bonus = $5, suggested_price = $6,
				     updated_at = NOW()
				 WHERE id = $7 AND user_id = $8
				 RETURNING id, client_id::text, carrier, iccid, phone_number, batch_name,
				           cost_price, expected_bonus, suggested_price, status,
				           sold_at, created_at, updated_at, deleted_at`,
				carrier, trimOpt(raw.PhoneNumber), trimOpt(raw.BatchName),
				raw.CostPrice, raw.ExpectedBonus, raw.SuggestedPrice,
				existingByClient.ID, uid,
			).Scan(
				&existingByClient.ID, &existingByClient.ClientID, &existingByClient.Carrier,
				&existingByClient.ICCID, &existingByClient.PhoneNumber, &existingByClient.BatchName,
				&existingByClient.CostPrice, &existingByClient.ExpectedBonus, &existingByClient.SuggestedPrice,
				&existingByClient.Status, &existingByClient.SoldAt, &existingByClient.CreatedAt,
				&existingByClient.UpdatedAt, &existingByClient.DeletedAt,
			); err != nil {
				return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تحديث الشريحة الموجودة")
			}
			saved = append(saved, existingByClient)
			continue
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر التحقق من الشريحة")
		}

		// 2. Check active ICCID duplicate for this user.
		var dupExists bool
		if err := tx.QueryRow(c.Context(),
			`SELECT EXISTS(SELECT 1 FROM sim_inventory WHERE user_id = $1 AND iccid = $2 AND deleted_at IS NULL)`,
			uid, iccid,
		).Scan(&dupExists); err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر فحص تكرار ICCID")
		}
		if dupExists {
			duplicates = append(duplicates, iccid)
			continue
		}

		// 3. Insert fresh SIM row.
		var it InventoryDTO
		if err := tx.QueryRow(c.Context(),
			`INSERT INTO sim_inventory (
				client_id, user_id, carrier, iccid, phone_number, batch_name,
				cost_price, expected_bonus, suggested_price, status, updated_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 'in_stock', NOW())
			RETURNING id, client_id::text, carrier, iccid, phone_number, batch_name,
			          cost_price, expected_bonus, suggested_price, status,
			          sold_at, created_at, updated_at, deleted_at`,
			clientUUID, uid, carrier, iccid, trimOpt(raw.PhoneNumber), trimOpt(raw.BatchName),
			raw.CostPrice, raw.ExpectedBonus, raw.SuggestedPrice,
		).Scan(
			&it.ID, &it.ClientID, &it.Carrier, &it.ICCID, &it.PhoneNumber, &it.BatchName,
			&it.CostPrice, &it.ExpectedBonus, &it.SuggestedPrice, &it.Status,
			&it.SoldAt, &it.CreatedAt, &it.UpdatedAt, &it.DeletedAt,
		); err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر حفظ الشريحة في المخزون")
		}
		saved = append(saved, it)
	}

	if err := tx.Commit(c.Context()); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "commit_error", "تعذر تأكيد حفظ الوجبة")
	}

	return middleware.Created(c, fiber.Map{
		"items":      saved,
		"duplicates": duplicates,
	})
}

// SoftDeleteInventory handles DELETE /api/v2/sims/inventory/:client_id.
func (h *Handler) SoftDeleteInventory(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	clientUUID, err := uuid.Parse(strings.TrimSpace(c.Params("client_id")))
	if err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_client_id", "معرف الشريحة غير صالح")
	}

	var deletedAt time.Time
	err = h.Pool.QueryRow(c.Context(),
		`UPDATE sim_inventory
		 SET deleted_at = NOW(), updated_at = NOW()
		 WHERE user_id = $1 AND client_id = $2 AND deleted_at IS NULL
		 RETURNING deleted_at`,
		uid, clientUUID,
	).Scan(&deletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return middleware.Fail(c, fiber.StatusNotFound, "sim_not_found", "الشريحة غير موجودة في المخزون")
	}
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر أرشفة الشريحة")
	}
	return middleware.OK(c, fiber.Map{
		"client_id":  clientUUID.String(),
		"deleted_at": deletedAt,
	})
}

// CreateSale handles POST /api/v2/sims/sales atomically with FOR UPDATE.
func (h *Handler) CreateSale(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	var req struct {
		ClientID          string     `json:"client_id"`
		Carrier           string     `json:"carrier"`
		BundleName        string     `json:"bundle_name"`
		ICCID             string     `json:"iccid"`
		SimCost           int64      `json:"sim_cost"`
		CreditLoaded      int64      `json:"credit_loaded"`
		CarrierBonus      int64      `json:"carrier_bonus"`
		CarrierCommission int64      `json:"carrier_commission"`
		SalePrice         int64      `json:"sale_price"`
		NetProfit         *int64     `json:"net_profit"`
		CashDelta         *int64     `json:"cash_delta"`
		CustomerName      *string    `json:"customer_name"`
		CustomerPhone     *string    `json:"customer_phone"`
		Note              *string    `json:"note"`
		SoldAt            *time.Time `json:"sold_at"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_json", "بيانات الطلب غير صالحة")
	}

	clientUUID, err := uuid.Parse(strings.TrimSpace(req.ClientID))
	if err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_client_id", "معرف عملية البيع client_id يجب أن يكون UUID صالحاً")
	}
	carrier := strings.ToLower(strings.TrimSpace(req.Carrier))
	if !isValidCarrier(carrier) {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_carrier", "شركة الاتصالات غير صالحة (zain/asiacell/korek)")
	}
	if req.SimCost < 0 || req.CreditLoaded < 0 || req.CarrierBonus < 0 || req.CarrierCommission < 0 || req.SalePrice < 0 {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_amount", "المبالغ لا يمكن أن تكون سالبة")
	}
	iccid := strings.TrimSpace(req.ICCID)
	soldAt := time.Now().UTC()
	if req.SoldAt != nil && !req.SoldAt.IsZero() {
		soldAt = req.SoldAt.UTC()
	}

	netProfit := (req.SalePrice + req.CarrierBonus + req.CarrierCommission) - (req.SimCost + req.CreditLoaded)
	if req.NetProfit != nil {
		netProfit = *req.NetProfit
	}
	cashDelta := req.SalePrice - req.CreditLoaded
	if req.CashDelta != nil {
		cashDelta = *req.CashDelta
	}

	tx, err := h.Pool.Begin(c.Context())
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر بدء المعاملة")
	}
	defer func() { _ = tx.Rollback(c.Context()) }()

	// Idempotent replay check FIRST (before checking already_sold on inventory!).
	var existing SaleDTO
	err = tx.QueryRow(c.Context(),
		`SELECT id, client_id::text, sim_inventory_id, carrier, bundle_name, iccid,
		        sim_cost, credit_loaded, carrier_bonus, carrier_commission, sale_price,
		        net_profit, cash_delta, customer_name, customer_phone, note,
		        sold_at, created_at, updated_at, deleted_at
		 FROM sim_sales
		 WHERE user_id = $1 AND client_id = $2`,
		uid, clientUUID,
	).Scan(
		&existing.ID, &existing.ClientID, &existing.SimInventoryID, &existing.Carrier,
		&existing.BundleName, &existing.ICCID, &existing.SimCost, &existing.CreditLoaded,
		&existing.CarrierBonus, &existing.CarrierCommission, &existing.SalePrice,
		&existing.NetProfit, &existing.CashDelta, &existing.CustomerName,
		&existing.CustomerPhone, &existing.Note, &existing.SoldAt,
		&existing.CreatedAt, &existing.UpdatedAt, &existing.DeletedAt,
	)
	if err == nil {
		return middleware.OK(c, fiber.Map{"sale": existing, "idempotent_replay": true})
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر التحقق من عملية البيع")
	}

	// Lock matching active inventory SIM if ICCID was supplied.
	var simInvID *int64
	if iccid != "" {
		var invID int64
		var invStatus string
		invErr := tx.QueryRow(c.Context(),
			`SELECT id, status FROM sim_inventory
			 WHERE user_id = $1 AND iccid = $2 AND deleted_at IS NULL
			 FOR UPDATE`,
			uid, iccid,
		).Scan(&invID, &invStatus)
		if invErr == nil {
			if invStatus == "sold" {
				return middleware.Fail(c, fiber.StatusConflict, "already_sold", "هذه الشريحة مسجلة كمباعة مسبقاً")
			}
			if _, err := tx.Exec(c.Context(),
				`UPDATE sim_inventory SET status = 'sold', sold_at = $1, updated_at = NOW()
				 WHERE id = $2 AND user_id = $3`,
				soldAt, invID, uid,
			); err != nil {
				return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تحديث حالة الشريحة في المخزون")
			}
			simInvID = &invID
		} else if !errors.Is(invErr, pgx.ErrNoRows) {
			return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر قفل الشريحة في المخزون")
		}
	}

	var s SaleDTO
	err = tx.QueryRow(c.Context(),
		`INSERT INTO sim_sales (
			client_id, user_id, sim_inventory_id, carrier, bundle_name, iccid,
			sim_cost, credit_loaded, carrier_bonus, carrier_commission, sale_price,
			net_profit, cash_delta, customer_name, customer_phone, note, sold_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,NOW())
		RETURNING id, client_id::text, sim_inventory_id, carrier, bundle_name, iccid,
		          sim_cost, credit_loaded, carrier_bonus, carrier_commission, sale_price,
		          net_profit, cash_delta, customer_name, customer_phone, note,
		          sold_at, created_at, updated_at, deleted_at`,
		clientUUID, uid, simInvID, carrier, strings.TrimSpace(req.BundleName), iccid,
		req.SimCost, req.CreditLoaded, req.CarrierBonus, req.CarrierCommission, req.SalePrice,
		netProfit, cashDelta, trimOpt(req.CustomerName), trimOpt(req.CustomerPhone), trimOpt(req.Note), soldAt,
	).Scan(
		&s.ID, &s.ClientID, &s.SimInventoryID, &s.Carrier,
		&s.BundleName, &s.ICCID, &s.SimCost, &s.CreditLoaded,
		&s.CarrierBonus, &s.CarrierCommission, &s.SalePrice,
		&s.NetProfit, &s.CashDelta, &s.CustomerName,
		&s.CustomerPhone, &s.Note, &s.SoldAt,
		&s.CreatedAt, &s.UpdatedAt, &s.DeletedAt,
	)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر تسجيل عملية بيع الخط")
	}

	if err := tx.Commit(c.Context()); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "commit_error", "تعذر تأكيد البيع")
	}

	return middleware.Created(c, fiber.Map{"sale": s})
}

// ListSales handles GET /api/v2/sims/sales.
func (h *Handler) ListSales(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	includeDeleted := strings.EqualFold(strings.TrimSpace(c.Query("include_deleted")), "true")
	carrier := strings.ToLower(strings.TrimSpace(c.Query("carrier")))
	fromRaw := strings.TrimSpace(c.Query("from"))
	toRaw := strings.TrimSpace(c.Query("to"))
	sinceRaw := strings.TrimSpace(c.Query("since"))

	clauses := []string{"user_id = $1"}
	args := []any{uid}

	if !includeDeleted {
		clauses = append(clauses, "deleted_at IS NULL")
	}
	if carrier != "" {
		if !isValidCarrier(carrier) {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_carrier", "شركة الاتصالات غير صالحة")
		}
		args = append(args, carrier)
		clauses = append(clauses, fmt.Sprintf("carrier = $%d", len(args)))
	}
	if fromRaw != "" {
		t, err := parseTimeFilter(fromRaw, false)
		if err != nil {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_from", "صيغة from غير صالحة")
		}
		args = append(args, t)
		clauses = append(clauses, fmt.Sprintf("sold_at >= $%d", len(args)))
	}
	if toRaw != "" {
		t, err := parseTimeFilter(toRaw, true)
		if err != nil {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_to", "صيغة to غير صالحة")
		}
		args = append(args, t)
		clauses = append(clauses, fmt.Sprintf("sold_at <= $%d", len(args)))
	}
	if sinceRaw != "" {
		t, err := parseTimeFilter(sinceRaw, false)
		if err != nil {
			return middleware.Fail(c, fiber.StatusBadRequest, "invalid_since", "صيغة since غير صالحة")
		}
		args = append(args, t)
		clauses = append(clauses, fmt.Sprintf("updated_at >= $%d", len(args)))
	}

	sql := `SELECT id, client_id::text, sim_inventory_id, carrier, bundle_name, iccid,
	               sim_cost, credit_loaded, carrier_bonus, carrier_commission, sale_price,
	               net_profit, cash_delta, customer_name, customer_phone, note,
	               sold_at, created_at, updated_at, deleted_at
	        FROM sim_sales
	        WHERE ` + strings.Join(clauses, " AND ") + `
	        ORDER BY sold_at DESC, id DESC`

	rows, err := h.Pool.Query(c.Context(), sql, args...)
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر جلب سجل مبيعات الخطوط")
	}
	defer rows.Close()

	sales := make([]SaleDTO, 0)
	for rows.Next() {
		var s SaleDTO
		if err := rows.Scan(
			&s.ID, &s.ClientID, &s.SimInventoryID, &s.Carrier,
			&s.BundleName, &s.ICCID, &s.SimCost, &s.CreditLoaded,
			&s.CarrierBonus, &s.CarrierCommission, &s.SalePrice,
			&s.NetProfit, &s.CashDelta, &s.CustomerName,
			&s.CustomerPhone, &s.Note, &s.SoldAt,
			&s.CreatedAt, &s.UpdatedAt, &s.DeletedAt,
		); err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "scan_error", "تعذر قراءة سجل المبيعات")
		}
		sales = append(sales, s)
	}
	return middleware.OK(c, fiber.Map{"sales": sales})
}

// SoftDeleteSale handles DELETE /api/v2/sims/sales/:client_id.
// Atomically soft-deletes the sale and reverts any linked sim_inventory row back to in_stock.
func (h *Handler) SoftDeleteSale(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	clientUUID, err := uuid.Parse(strings.TrimSpace(c.Params("client_id")))
	if err != nil {
		return middleware.Fail(c, fiber.StatusBadRequest, "invalid_client_id", "معرف عملية البيع غير صالح")
	}

	tx, err := h.Pool.Begin(c.Context())
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر بدء المعاملة")
	}
	defer func() { _ = tx.Rollback(c.Context()) }()

	var simInvID *int64
	var deletedAt time.Time
	err = tx.QueryRow(c.Context(),
		`UPDATE sim_sales
		 SET deleted_at = NOW(), updated_at = NOW()
		 WHERE user_id = $1 AND client_id = $2 AND deleted_at IS NULL
		 RETURNING sim_inventory_id, deleted_at`,
		uid, clientUUID,
	).Scan(&simInvID, &deletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return middleware.Fail(c, fiber.StatusNotFound, "sale_not_found", "عملية البيع غير موجودة")
	}
	if err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر أرشفة عملية البيع")
	}

	reverted := false
	if simInvID != nil {
		res, err := tx.Exec(c.Context(),
			`UPDATE sim_inventory
			 SET status = 'in_stock', sold_at = NULL, updated_at = NOW()
			 WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`,
			*simInvID, uid,
		)
		if err != nil {
			return middleware.Fail(c, fiber.StatusInternalServerError, "db_error", "تعذر إرجاع الشريحة إلى المخزون")
		}
		reverted = res.RowsAffected() > 0
	}

	if err := tx.Commit(c.Context()); err != nil {
		return middleware.Fail(c, fiber.StatusInternalServerError, "commit_error", "تعذر تأكيد الأرشفة")
	}

	return middleware.OK(c, fiber.Map{
		"client_id":         clientUUID.String(),
		"deleted_at":        deletedAt,
		"inventory_reverted": reverted,
	})
}
