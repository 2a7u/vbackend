package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"venus_backend/internal/config"
	"venus_backend/internal/db"
	"venus_backend/internal/server"
	"venus_backend/internal/vault"
)

func startPhase2PG(t *testing.T) (*pgxpool.Pool, func()) {
	t.Helper()
	if extURL := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL")); extURL != "" {
		pool, err := db.Connect(context.Background(), extURL)
		if err != nil {
			t.Fatalf("connect TEST_DATABASE_URL: %v", err)
		}
		if err := db.InitSchema(context.Background(), pool); err != nil {
			pool.Close()
			t.Fatalf("InitSchema: %v", err)
		}
		return pool, pool.Close
	}

	tmpDir := t.TempDir()
	epg := embeddedpostgres.NewDatabase(
		embeddedpostgres.DefaultConfig().
			Port(9878).
			Username("venus_p2_test").
			Password("venus_p2_pwd").
			Database("venus_p2_db").
			RuntimePath(filepath.Join(tmpDir, "runtime")).
			DataPath(filepath.Join(tmpDir, "data")).
			BinariesPath(filepath.Join(tmpDir, "bin")),
	)
	if err := epg.Start(); err != nil {
		t.Fatalf("start embedded postgres: %v", err)
	}
	dsn := "postgres://venus_p2_test:venus_p2_pwd@127.0.0.1:9878/venus_p2_db?sslmode=disable"
	pool, err := db.Connect(context.Background(), dsn)
	if err != nil {
		_ = epg.Stop()
		t.Fatalf("connect embedded postgres: %v", err)
	}
	if err := db.InitSchema(context.Background(), pool); err != nil {
		pool.Close()
		_ = epg.Stop()
		t.Fatalf("InitSchema: %v", err)
	}
	return pool, func() {
		pool.Close()
		_ = epg.Stop()
	}
}

func TestPhase2SimsExpensesLifecycle(t *testing.T) {
	pool, cleanup := startPhase2PG(t)
	defer cleanup()

	app := server.New(pool, config.Config{
		Port:                 "8080",
		JWTSecret:            "v2-clean-phase2-integration-secret!",
		JWTTTL:               24 * time.Hour,
		CORSOrigins:          "*",
		VoucherEncryptionKey: vault.GenerateTestKeyHex(),
	})

	// Register User A & User B
	reg := func(email, phone string) string {
		st, env := doJSON(t, app, http.MethodPost, "/api/v2/auth/register", "", map[string]any{
			"full_name": "تاجر اختبار",
			"shop_name": "مكتب النور",
			"phone":     phone,
			"email":     email,
			"password":  "Secret123!",
		})
		if st != http.StatusCreated || !env.OK {
			t.Fatalf("register %s failed: %d %+v", email, st, env)
		}
		var out struct {
			Token string `json:"token"`
		}
		_ = json.Unmarshal(env.Data, &out)
		return out.Token
	}
	tokA := reg("trader_a@example.com", "07701111111")
	tokB := reg("trader_b@example.com", "07802222222")

	// 1. Batch SIM restock + idempotent retry with same client_id
	sim1ClientID := uuid.NewString()
	sim2ClientID := uuid.NewString()
	batchPayload := map[string]any{
		"items": []map[string]any{
			{
				"client_id":       sim1ClientID,
				"carrier":         "zain",
				"iccid":           "8996401000000000001",
				"batch_name":      "وجبة بغداد",
				"cost_price":      2000,
				"expected_bonus":  1500,
				"suggested_price": 7000,
			},
			{
				"client_id":       sim2ClientID,
				"carrier":         "asiacell",
				"iccid":           "8996402000000000002",
				"batch_name":      "وجبة آسياسيل",
				"cost_price":      2500,
				"expected_bonus":  1000,
				"suggested_price": 6500,
			},
		},
	}
	st, env := doJSON(t, app, http.MethodPost, "/api/v2/sims/inventory/batch", tokA, batchPayload)
	if st != http.StatusCreated || !env.OK {
		t.Fatalf("batch restock expected 201, got %d %+v", st, env)
	}
	// Idempotent retry
	st, env = doJSON(t, app, http.MethodPost, "/api/v2/sims/inventory/batch", tokA, batchPayload)
	if st != http.StatusCreated || !env.OK {
		t.Fatalf("batch restock retry expected 201, got %d %+v", st, env)
	}
	var invCount int
	if err := pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM sim_inventory WHERE deleted_at IS NULL`).Scan(&invCount); err != nil {
		t.Fatalf("count sim_inventory: %v", err)
	}
	if invCount != 2 {
		t.Fatalf("expected strictly 2 sim_inventory rows after retry, got %d", invCount)
	}

	// 2. SIM sale -> marks SIM sold + idempotent retry + duplicate ICCID conflict (409)
	saleClientID := uuid.NewString()
	salePayload := map[string]any{
		"client_id":          saleClientID,
		"carrier":            "zain",
		"bundle_name":        "كفو 15",
		"iccid":              "8996401000000000001",
		"sim_cost":           2000,
		"credit_loaded":      1500,
		"carrier_bonus":      1500,
		"carrier_commission": 500,
		"sale_price":         7000,
		"customer_name":      "مصطفى سعد",
		"customer_phone":     "07703334455",
	}
	// net_profit = (7000 + 1500 + 500) - (2000 + 1500) = 5500
	// cash_delta = 7000 - 1500 = 5500
	st, env = doJSON(t, app, http.MethodPost, "/api/v2/sims/sales", tokA, salePayload)
	if st != http.StatusCreated || !env.OK {
		t.Fatalf("create sim sale expected 201, got %d %+v", st, env)
	}
	// Verify inventory status flipped to sold
	var simStatus string
	if err := pool.QueryRow(context.Background(), `SELECT status FROM sim_inventory WHERE client_id = $1`, sim1ClientID).Scan(&simStatus); err != nil {
		t.Fatalf("query sim status: %v", err)
	}
	if simStatus != "sold" {
		t.Fatalf("expected sim status 'sold', got %q", simStatus)
	}
	// Idempotent retry with SAME client_id -> 200 ok
	st, env = doJSON(t, app, http.MethodPost, "/api/v2/sims/sales", tokA, salePayload)
	if st != http.StatusOK || !env.OK {
		t.Fatalf("idempotent sim sale retry expected 200, got %d %+v", st, env)
	}
	// Selling already-sold ICCID with NEW client_id -> 409 already_sold
	dupSale := map[string]any{
		"client_id":  uuid.NewString(),
		"carrier":    "zain",
		"iccid":      "8996401000000000001",
		"sale_price": 7000,
	}
	st, env = doJSON(t, app, http.MethodPost, "/api/v2/sims/sales", tokA, dupSale)
	if st != http.StatusConflict || env.Code != "already_sold" {
		t.Fatalf("expected 409 already_sold, got %d %+v", st, env)
	}

	// 3. Add 2 expenses + idempotent retry
	exp1ClientID := uuid.NewString()
	exp2ClientID := uuid.NewString()
	exp1 := map[string]any{"client_id": exp1ClientID, "title": "إيجار يومي", "category": "تشغيل", "amount": 1000}
	exp2 := map[string]any{"client_id": exp2ClientID, "title": "قرطاسية", "category": "نثريات", "amount": 500}
	if st, env := doJSON(t, app, http.MethodPost, "/api/v2/expenses", tokA, exp1); st != http.StatusCreated || !env.OK {
		t.Fatalf("add expense 1 failed: %d %+v", st, env)
	}
	if st, env := doJSON(t, app, http.MethodPost, "/api/v2/expenses", tokA, exp1); st != http.StatusOK || !env.OK {
		t.Fatalf("retry expense 1 expected 200, got %d %+v", st, env)
	}
	if st, env := doJSON(t, app, http.MethodPost, "/api/v2/expenses", tokA, exp2); st != http.StatusCreated || !env.OK {
		t.Fatalf("add expense 2 failed: %d %+v", st, env)
	}

	// 4. Verify GET /api/v2/ledger/summary math accuracy
	st, env = doJSON(t, app, http.MethodGet, "/api/v2/ledger/summary?all=true", tokA, nil)
	if st != http.StatusOK || !env.OK {
		t.Fatalf("ledger summary failed: %d %+v", st, env)
	}
	var sum struct {
		GrossProfit        int64 `json:"gross_profit"`
		TotalExpenses      int64 `json:"total_expenses"`
		NetProfit          int64 `json:"net_profit"`
		CashInDrawer       int64 `json:"cash_in_drawer"`
		PendingCommissions int64 `json:"pending_commissions"`
		SimSalesCount      int64 `json:"sim_sales_count"`
		InStockSimsCount   int64 `json:"in_stock_sims_count"`
	}
	_ = json.Unmarshal(env.Data, &sum)
	if sum.GrossProfit != 5500 || sum.TotalExpenses != 1500 || sum.NetProfit != 4000 || sum.CashInDrawer != 4000 || sum.PendingCommissions != 2000 || sum.SimSalesCount != 1 || sum.InStockSimsCount != 1 {
		t.Fatalf("unexpected ledger summary math: %+v", sum)
	}

	// 5. Cross-user isolation (User B gets 404 on User A's resources)
	for _, path := range []string{
		"/api/v2/sims/inventory/" + sim2ClientID,
		"/api/v2/sims/sales/" + saleClientID,
		"/api/v2/expenses/" + exp1ClientID,
	} {
		st, _ := doJSON(t, app, http.MethodDelete, path, tokB, nil)
		if st != http.StatusNotFound {
			t.Fatalf("cross-tenant DELETE %s expected 404, got %d", path, st)
		}
	}

	// 6. Soft-delete SIM sale -> reverts SIM back to in_stock & preserves soft-deleted row in DB
	st, env = doJSON(t, app, http.MethodDelete, "/api/v2/sims/sales/"+saleClientID, tokA, nil)
	if st != http.StatusOK || !env.OK {
		t.Fatalf("soft-delete sim sale expected 200, got %d %+v", st, env)
	}
	if err := pool.QueryRow(context.Background(), `SELECT status FROM sim_inventory WHERE client_id = $1`, sim1ClientID).Scan(&simStatus); err != nil {
		t.Fatalf("query reverted sim status: %v", err)
	}
	if simStatus != "in_stock" {
		t.Fatalf("expected reverted sim status 'in_stock', got %q", simStatus)
	}
	var deletedAt *time.Time
	if err := pool.QueryRow(context.Background(), `SELECT deleted_at FROM sim_sales WHERE client_id = $1`, saleClientID).Scan(&deletedAt); err != nil {
		t.Fatalf("physical sim_sales row missing after soft delete! err=%v", err)
	}
	if deletedAt == nil {
		t.Fatal("expected sim_sales.deleted_at IS NOT NULL after soft delete")
	}
}
