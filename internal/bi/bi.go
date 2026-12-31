package bi

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	Pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{Pool: pool}
}

type BIDashboard struct {
	PeakSalesHours     map[int]int64 `json:"peak_sales_hours"`      // hour (0-23) -> volume IQD
	TopGovernorates    map[string]int64 `json:"top_governorates"`   // governorate -> volume IQD
	SubscriptionProfit int64         `json:"subscription_profit"`  // IQD
	VouchersProfit     int64         `json:"vouchers_profit"`      // IQD
	TotalNetProfit     int64         `json:"total_net_profit"`     // IQD
	RetentionRate      float64       `json:"retention_rate"`       // percentage
	ChurnRate          float64       `json:"churn_rate"`           // percentage
	ActiveSubscribers  int           `json:"active_subscribers"`
	TotalSubscribers   int           `json:"total_subscribers"`
	GeneratedAt        time.Time     `json:"generated_at"`
}

type ServerHealth struct {
	Status           string    `json:"status"`
	DBLatencyMs      int64     `json:"db_latency_ms"`
	DBConnected      bool      `json:"db_connected"`
	GoroutinesCount  int       `json:"goroutines_count"`
	AllocatedRAMMB   float64   `json:"allocated_ram_mb"`
	TotalAllocRAMMB  float64   `json:"total_alloc_ram_mb"`
	SystemRAMMB      float64   `json:"system_ram_mb"`
	NumGC            uint32    `json:"num_gc"`
	ServerTimeUTC    time.Time `json:"server_time_utc"`
	ServerTimeBaghdad string   `json:"server_time_baghdad"`
}

// GetBIDashboard fetches aggregated analytics without hitting heavy live row locks.
func (s *Service) GetBIDashboard(ctx context.Context) (*BIDashboard, error) {
	board := &BIDashboard{
		PeakSalesHours:  make(map[int]int64),
		TopGovernorates: make(map[string]int64),
		GeneratedAt:     time.Now().UTC(),
	}

	// 1. Peak sales hours from sim_sales & credit_sales
	hRows, err := s.Pool.Query(ctx,
		`SELECT EXTRACT(HOUR FROM created_at)::int AS hr, COALESCE(SUM(sell_price), 0)
		 FROM sim_sales
		 WHERE created_at >= now() - interval '30 days' AND is_deleted = FALSE AND deleted_at IS NULL
		 GROUP BY hr
		 ORDER BY hr ASC`,
	)
	if err == nil {
		defer hRows.Close()
		for hRows.Next() {
			var hr int
			var vol int64
			if err := hRows.Scan(&hr, &vol); err == nil {
				board.PeakSalesHours[hr] = vol
			}
		}
	}

	// 2. Active subscribers and churn calculations
	var totalSubs, activeSubs, expiredSubs int
	_ = s.Pool.QueryRow(ctx,
		`SELECT 
			COUNT(*) FILTER (WHERE role = 'subscriber'),
			COUNT(*) FILTER (WHERE role = 'subscriber' AND status = 'active' AND (subscription_ends_at IS NULL OR subscription_ends_at > now())),
			COUNT(*) FILTER (WHERE role = 'subscriber' AND (status = 'suspended' OR (subscription_ends_at IS NOT NULL AND subscription_ends_at <= now())))
		 FROM users`,
	).Scan(&totalSubs, &activeSubs, &expiredSubs)

	board.TotalSubscribers = totalSubs
	board.ActiveSubscribers = activeSubs

	if totalSubs > 0 {
		board.RetentionRate = (float64(activeSubs) / float64(totalSubs)) * 100.0
		board.ChurnRate = (float64(expiredSubs) / float64(totalSubs)) * 100.0
	}

	// 3. Profits: vouchers net profit + subscriptions revenue
	var vProfit, sRevenue int64
	_ = s.Pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(net_profit), 0) FROM vouchers_vault WHERE is_sold = true`,
	).Scan(&vProfit)

	_ = s.Pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount), 0) FROM zaincash_transactions WHERE status = 'SUCCESS' AND order_type = 'subscription'`,
	).Scan(&sRevenue)

	board.VouchersProfit = vProfit
	board.SubscriptionProfit = sRevenue
	board.TotalNetProfit = vProfit + sRevenue

	return board, nil
}

// GetServerHealth calculates live server and PostgreSQL diagnostics.
func (s *Service) GetServerHealth(ctx context.Context) ServerHealth {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	loc, err := time.LoadLocation("Asia/Baghdad")
	if err != nil {
		loc = time.FixedZone("UTC+3", 3*3600)
	}

	health := ServerHealth{
		Status:            "healthy",
		GoroutinesCount:   runtime.NumGoroutine(),
		AllocatedRAMMB:    float64(m.Alloc) / 1024 / 1024,
		TotalAllocRAMMB:   float64(m.TotalAlloc) / 1024 / 1024,
		SystemRAMMB:       float64(m.Sys) / 1024 / 1024,
		NumGC:             m.NumGC,
		ServerTimeUTC:     time.Now().UTC(),
		ServerTimeBaghdad: time.Now().In(loc).Format("2006-01-02 15:04:05 MST"),
	}

	// PostgreSQL Ping and roundtrip latency
	if s.Pool != nil {
		start := time.Now()
		pingErr := s.Pool.Ping(ctx)
		health.DBLatencyMs = time.Since(start).Milliseconds()
		health.DBConnected = (pingErr == nil)
	}

	if !health.DBConnected {
		health.Status = "degraded"
	}

	return health
}

// GenerateFullBackup creates a structured JSON backup of ALL core operational tables.
// Password hashes are excluded and voucher PINs remain strictly encrypted (AES-256-GCM) with ZERO plaintext.
func (s *Service) GenerateFullBackup(ctx context.Context) ([]byte, error) {
	backup := make(map[string]any)
	backup["generated_at"] = time.Now().UTC().Format(time.RFC3339)
	backup["platform"] = "VENUS POS"
	backup["version"] = "2.1"

	if s.Pool == nil {
		return json.MarshalIndent(backup, "", "  ")
	}

	tables := []struct {
		key   string
		query string
	}{
		{
			key: "users",
			query: `SELECT id, merchant_id, email, full_name, store_name, phone, role, is_approved,
			               wallet_balance, credit_limit, wallet_status, status, plan_name,
			               subscription_ends_at, device_id, is_device_locked, created_at, updated_at
			        FROM users ORDER BY id ASC`,
		},
		{
			key:   "subscriptions",
			query: `SELECT id, user_id, plan, amount, provider, provider_ref, status, started_at, expires_at, created_at FROM subscriptions ORDER BY id ASC`,
		},
		{
			key:   "activation_codes",
			query: `SELECT id, code, plan_name, duration_days, price_iqd, is_used, used_by_user_id, used_at, created_at FROM activation_codes ORDER BY id ASC`,
		},
		{
			key:   "zaincash_transactions",
			query: `SELECT id, user_id, amount, amount_iqd, order_id, transaction_id, msisdn, purpose, order_type, plan_key, plan_name, duration_days, status, created_at, completed_at FROM zaincash_transactions ORDER BY id ASC`,
		},
		{
			key:   "ledger_entries",
			query: `SELECT id, tx_id, account_id, debit, credit, balance_after, currency, ref_type, ref_id, idempotency_key, prev_hash, hash, created_at FROM ledger_entries ORDER BY id ASC`,
		},
		{
			key:   "digital_cards",
			query: `SELECT id, category_id, title, category, image_url, buy_price, sell_price, active, created_at, updated_at FROM digital_cards ORDER BY id ASC`,
		},
		{
			// Encrypted PINs ONLY — never export plaintext PIN column
			key: "vouchers_vault",
			query: `SELECT id, user_id, brand_id, voucher_id, serial_number, pin_encrypted, nonce, key_version,
			               pin_hmac, cost_price, selling_price, is_sold, sold_to_user_id, sold_to_store_name,
			               sold_at, sold_price, status, created_at
			        FROM vouchers_vault ORDER BY id ASC`,
		},
		{
			key:   "sim_inventory",
			query: `SELECT id, user_id, barcode, phone_number, operator, batch_name, purchase_price, selling_price, reward, status, created_at, sold_at, updated_at FROM sim_inventory ORDER BY id ASC`,
		},
		{
			key:   "sim_sales",
			query: `SELECT id, user_id, sim_id, barcode, operator, purchase_price, selling_price, reward, profit, notes, sim_cost, added_credit_cost, activation_reward, monthly_commission, sold_by_name, client_request_id, is_deleted, deleted_at, created_at, updated_at FROM sim_sales ORDER BY id ASC`,
		},
		{
			key:   "credit_sales",
			query: `SELECT id, user_id, operator, category, cost_price, selling_price, profit, sold_by_name, client_request_id, is_deleted, deleted_at, created_at FROM credit_sales ORDER BY id ASC`,
		},
		{
			key:   "debt_contracts",
			query: `SELECT id, user_id, debtor_name, phone, description, sale_type, cost_price, total_amount, paid_amount, status, due_date, monthly_installment_amount, installment_months_count, start_date, first_due_date, notes, last_whatsapp_reminder_at, is_deleted, deleted_at, created_at, updated_at FROM debt_contracts ORDER BY id ASC`,
		},
		{
			key:   "debt_payments",
			query: `SELECT id, user_id, contract_id, amount, previous_balance, remaining_amount, note, is_deleted, deleted_at, created_at FROM debt_payments ORDER BY id ASC`,
		},
		{
			key:   "store_expenses",
			query: `SELECT id, user_id, title, amount, category, notes, is_deleted, deleted_at, created_at, updated_at FROM store_expenses ORDER BY id ASC`,
		},
	}

	for _, tbl := range tables {
		items, qErr := s.exportTableRows(ctx, tbl.query)
		if qErr != nil {
			return nil, fmt.Errorf("backup %s: %w", tbl.key, qErr)
		}
		backup[tbl.key] = items
	}

	return json.MarshalIndent(backup, "", "  ")
}

func (s *Service) exportTableRows(ctx context.Context, selectQuery string) ([]json.RawMessage, error) {
	rows, err := s.Pool.Query(ctx, fmt.Sprintf(`SELECT row_to_json(r) FROM (%s) r`, selectQuery))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]json.RawMessage, 0)
	for rows.Next() {
		var raw json.RawMessage
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		out = append(out, raw)
	}
	return out, rows.Err()
}
