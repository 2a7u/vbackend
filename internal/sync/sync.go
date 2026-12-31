package sync

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Tombstone struct {
	ID        int64     `json:"id"`
	TableName string    `json:"table_name"`
	RecordID  string    `json:"record_id"`
	DeletedAt time.Time `json:"deleted_at"`
}

type SyncDelta struct {
	Cursor     string                   `json:"cursor"`
	ServerTime time.Time                `json:"server_time"`
	Sims       []map[string]interface{} `json:"sims"`
	Sales      []map[string]interface{} `json:"sales"`
	Debts      []map[string]interface{} `json:"debts"`
	Expenses   []map[string]interface{} `json:"expenses"`
	Tombstones []Tombstone              `json:"tombstones"`
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

// ParseCursor converts cursor string into a time.Time.
func ParseCursor(cursorStr string) time.Time {
	if cursorStr == "" || cursorStr == "0" {
		return time.Time{}
	}
	// Try RFC3339Nano
	if t, err := time.Parse(time.RFC3339Nano, cursorStr); err == nil {
		return t.UTC()
	}
	// Try RFC3339
	if t, err := time.Parse(time.RFC3339, cursorStr); err == nil {
		return t.UTC()
	}
	// Try Unix Milliseconds
	if ms, err := strconv.ParseInt(cursorStr, 10, 64); err == nil {
		if ms > 1e11 { // ms
			return time.UnixMilli(ms).UTC()
		}
		return time.Unix(ms, 0).UTC()
	}
	return time.Time{}
}

// RecordTombstone records a deleted record for offline delta replication.
func (s *Service) RecordTombstone(ctx context.Context, merchantID int64, tableName, recordID string) error {
	if s.pool == nil {
		return nil
	}
	query := `
		INSERT INTO sync_tombstones (merchant_id, table_name, record_id, deleted_at)
		VALUES ($1, $2, $3, now());
	`
	_, err := s.pool.Exec(ctx, query, merchantID, tableName, recordID)
	return err
}

// GetDelta returns entities updated/deleted since the specified cursor for the merchant
// by querying the actual PostgreSQL tables (sim_inventory, sim_sales, debt_contracts, store_expenses, sync_tombstones).
func (s *Service) GetDelta(ctx context.Context, merchantID int64, cursorStr string) (*SyncDelta, error) {
	since := ParseCursor(cursorStr)
	now := time.Now().UTC()
	newCursor := now.Format(time.RFC3339Nano)

	delta := &SyncDelta{
		Cursor:     newCursor,
		ServerTime: now,
		Sims:       make([]map[string]interface{}, 0),
		Sales:      make([]map[string]interface{}, 0),
		Debts:      make([]map[string]interface{}, 0),
		Expenses:   make([]map[string]interface{}, 0),
		Tombstones: make([]Tombstone, 0),
	}

	if s.pool == nil {
		return delta, nil
	}

	// 1. SIM Inventory (sim_inventory)
	simsQuery := `
		SELECT id, barcode, COALESCE(phone_number, ''), operator, COALESCE(batch_name, ''),
		       purchase_price, selling_price, reward, status, created_at, sold_at, updated_at
		FROM sim_inventory
		WHERE user_id = $1 AND updated_at > $2
		ORDER BY updated_at ASC
		LIMIT 500;
	`
	simRows, err := s.pool.Query(ctx, simsQuery, merchantID, since)
	if err != nil {
		return nil, fmt.Errorf("sync query sim_inventory: %w", err)
	}
	for simRows.Next() {
		var id int64
		var barcode, phone, operator, batchName, status string
		var buyPrice, sellPrice, reward float64
		var soldAt *time.Time
		var createdAt, updatedAt time.Time
		if scanErr := simRows.Scan(&id, &barcode, &phone, &operator, &batchName, &buyPrice, &sellPrice, &reward, &status, &createdAt, &soldAt, &updatedAt); scanErr != nil {
			simRows.Close()
			return nil, fmt.Errorf("sync scan sim_inventory: %w", scanErr)
		}
		delta.Sims = append(delta.Sims, map[string]interface{}{
			"id":             id,
			"barcode":        barcode,
			"phone_number":   phone,
			"operator":       operator,
			"batch_name":     batchName,
			"purchase_price": buyPrice,
			"selling_price":  sellPrice,
			"buy_price":      buyPrice,
			"sell_price":     sellPrice,
			"reward":         reward,
			"status":         status,
			"is_sold":        status == "sold",
			"sold_at":        soldAt,
			"created_at":     createdAt,
			"updated_at":     updatedAt,
		})
	}
	if rowsErr := simRows.Err(); rowsErr != nil {
		simRows.Close()
		return nil, fmt.Errorf("sync rows sim_inventory: %w", rowsErr)
	}
	simRows.Close()

	// 2. SIM Sales (sim_sales)
	salesQuery := `
		SELECT id, COALESCE(sim_id, 0), barcode, operator, purchase_price, selling_price,
		       reward, profit, COALESCE(notes, ''), COALESCE(sold_by_name, ''), is_deleted, created_at, updated_at
		FROM sim_sales
		WHERE user_id = $1 AND updated_at > $2
		ORDER BY updated_at ASC
		LIMIT 500;
	`
	saleRows, err := s.pool.Query(ctx, salesQuery, merchantID, since)
	if err != nil {
		return nil, fmt.Errorf("sync query sim_sales: %w", err)
	}
	for saleRows.Next() {
		var id, simID int64
		var barcode, operator, notes, soldBy string
		var buyPrice, sellPrice, reward, profit float64
		var isDeleted bool
		var createdAt, updatedAt time.Time
		if scanErr := saleRows.Scan(&id, &simID, &barcode, &operator, &buyPrice, &sellPrice, &reward, &profit, &notes, &soldBy, &isDeleted, &createdAt, &updatedAt); scanErr != nil {
			saleRows.Close()
			return nil, fmt.Errorf("sync scan sim_sales: %w", scanErr)
		}
		delta.Sales = append(delta.Sales, map[string]interface{}{
			"id":             id,
			"sim_id":         simID,
			"barcode":        barcode,
			"operator":       operator,
			"purchase_price": buyPrice,
			"selling_price":  sellPrice,
			"cost_price":     buyPrice,
			"sale_price":     sellPrice,
			"reward":         reward,
			"profit":         profit,
			"notes":          notes,
			"sold_by_name":   soldBy,
			"is_deleted":     isDeleted,
			"created_at":     createdAt,
			"updated_at":     updatedAt,
		})
	}
	if rowsErr := saleRows.Err(); rowsErr != nil {
		saleRows.Close()
		return nil, fmt.Errorf("sync rows sim_sales: %w", rowsErr)
	}
	saleRows.Close()

	// 3. Debt Contracts (debt_contracts)
	debtsQuery := `
		SELECT id, debtor_name, COALESCE(phone, ''), COALESCE(description, ''), COALESCE(sale_type, 'cash'),
		       cost_price, total_amount, paid_amount, status, due_date, COALESCE(notes, ''), is_deleted, created_at, updated_at
		FROM debt_contracts
		WHERE user_id = $1 AND updated_at > $2
		ORDER BY updated_at ASC
		LIMIT 500;
	`
	debtRows, err := s.pool.Query(ctx, debtsQuery, merchantID, since)
	if err != nil {
		return nil, fmt.Errorf("sync query debt_contracts: %w", err)
	}
	for debtRows.Next() {
		var id int64
		var debtorName, phone, desc, saleType, status, notes string
		var costPrice, total, paid float64
		var dueDate *time.Time
		var isDeleted bool
		var createdAt, updatedAt time.Time
		if scanErr := debtRows.Scan(&id, &debtorName, &phone, &desc, &saleType, &costPrice, &total, &paid, &status, &dueDate, &notes, &isDeleted, &createdAt, &updatedAt); scanErr != nil {
			debtRows.Close()
			return nil, fmt.Errorf("sync scan debt_contracts: %w", scanErr)
		}
		delta.Debts = append(delta.Debts, map[string]interface{}{
			"id":               id,
			"debtor_name":      debtorName,
			"customer_name":    debtorName,
			"phone":            phone,
			"customer_phone":   phone,
			"description":      desc,
			"sale_type":        saleType,
			"cost_price":       costPrice,
			"total_amount":     total,
			"paid_amount":      paid,
			"remaining_amount": total - paid,
			"status":           status,
			"is_paid":          status == "completed",
			"due_date":         dueDate,
			"notes":            notes,
			"is_deleted":       isDeleted,
			"created_at":       createdAt,
			"updated_at":       updatedAt,
		})
	}
	if rowsErr := debtRows.Err(); rowsErr != nil {
		debtRows.Close()
		return nil, fmt.Errorf("sync rows debt_contracts: %w", rowsErr)
	}
	debtRows.Close()

	// 4. Store Expenses (store_expenses)
	expensesQuery := `
		SELECT id, title, amount, COALESCE(category, ''), COALESCE(notes, ''), is_deleted, created_at, updated_at
		FROM store_expenses
		WHERE user_id = $1 AND updated_at > $2
		ORDER BY updated_at ASC
		LIMIT 500;
	`
	expenseRows, err := s.pool.Query(ctx, expensesQuery, merchantID, since)
	if err != nil {
		return nil, fmt.Errorf("sync query store_expenses: %w", err)
	}
	for expenseRows.Next() {
		var id int64
		var title, category, notes string
		var amount float64
		var isDeleted bool
		var createdAt, updatedAt time.Time
		if scanErr := expenseRows.Scan(&id, &title, &amount, &category, &notes, &isDeleted, &createdAt, &updatedAt); scanErr != nil {
			expenseRows.Close()
			return nil, fmt.Errorf("sync scan store_expenses: %w", scanErr)
		}
		delta.Expenses = append(delta.Expenses, map[string]interface{}{
			"id":          id,
			"title":       title,
			"category":    category,
			"amount":      amount,
			"notes":       notes,
			"description": title,
			"is_deleted":  isDeleted,
			"created_at":  createdAt,
			"updated_at":  updatedAt,
		})
	}
	if rowsErr := expenseRows.Err(); rowsErr != nil {
		expenseRows.Close()
		return nil, fmt.Errorf("sync rows store_expenses: %w", rowsErr)
	}
	expenseRows.Close()

	// 5. Tombstones (sync_tombstones)
	tombQuery := `
		SELECT id, table_name, record_id, deleted_at
		FROM sync_tombstones
		WHERE merchant_id = $1 AND deleted_at > $2
		ORDER BY deleted_at ASC
		LIMIT 500;
	`
	tombRows, err := s.pool.Query(ctx, tombQuery, merchantID, since)
	if err != nil {
		return nil, fmt.Errorf("sync query sync_tombstones: %w", err)
	}
	for tombRows.Next() {
		var t Tombstone
		if scanErr := tombRows.Scan(&t.ID, &t.TableName, &t.RecordID, &t.DeletedAt); scanErr != nil {
			tombRows.Close()
			return nil, fmt.Errorf("sync scan sync_tombstones: %w", scanErr)
		}
		delta.Tombstones = append(delta.Tombstones, t)
	}
	if rowsErr := tombRows.Err(); rowsErr != nil {
		tombRows.Close()
		return nil, fmt.Errorf("sync rows sync_tombstones: %w", rowsErr)
	}
	tombRows.Close()

	return delta, nil
}
