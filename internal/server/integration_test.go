package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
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

type envelope struct {
	OK      bool            `json:"ok"`
	Data    json.RawMessage `json:"data"`
	Code    string          `json:"code"`
	Message string          `json:"message"`
}

func startTestPG(t *testing.T) (*pgxpool.Pool, func()) {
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
			Port(9877).
			Username("venus_v2_test").
			Password("venus_v2_pwd").
			Database("venus_v2_db").
			RuntimePath(filepath.Join(tmpDir, "runtime")).
			DataPath(filepath.Join(tmpDir, "data")).
			BinariesPath(filepath.Join(tmpDir, "bin")),
	)
	if err := epg.Start(); err != nil {
		t.Fatalf("start embedded postgres: %v", err)
	}

	dsn := "postgres://venus_v2_test:venus_v2_pwd@127.0.0.1:9877/venus_v2_db?sslmode=disable"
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

func doJSON(t *testing.T, app interface {
	Test(req *http.Request, msTimeout ...int) (*http.Response, error)
}, method, path, token string, body any) (int, envelope) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := app.Test(req, 10000)
	if err != nil {
		t.Fatalf("%s %s failed: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("invalid envelope JSON for %s %s (HTTP %d): %s", method, path, resp.StatusCode, string(raw))
	}
	return resp.StatusCode, env
}

func TestPhase1FullLifecycle(t *testing.T) {
	pool, cleanup := startTestPG(t)
	defer cleanup()

	// Verify idempotent re-run of InitSchema does not fail or wipe anything.
	if err := db.InitSchema(context.Background(), pool); err != nil {
		t.Fatalf("second InitSchema failed: %v", err)
	}

	cfg := config.Config{
		Port:                 "8080",
		JWTSecret:            "v2-clean-integration-test-secret-key!",
		JWTTTL:               24 * time.Hour,
		CORSOrigins:          "*",
		VoucherEncryptionKey: vault.GenerateTestKeyHex(),
	}
	app := server.New(pool, cfg)

	// 1. Health check
	status, env := doJSON(t, app, http.MethodGet, "/healthz", "", nil)
	if status != http.StatusOK || !env.OK {
		t.Fatalf("healthz expected 200 ok=true, got %d %+v", status, env)
	}

	// 2. Register user 1 (+ duplicate rejection)
	status, env = doJSON(t, app, http.MethodPost, "/api/v2/auth/register", "", map[string]any{
		"full_name": "علي حسين",
		"shop_name": "مكتب علي للاتصالات",
		"phone":     "07701234567",
		"email":     "ali@example.com",
		"password":  "Secret123!",
	})
	if status != http.StatusCreated || !env.OK {
		t.Fatalf("register expected 201 ok=true, got %d %+v", status, env)
	}
	var regResp struct {
		Token string `json:"token"`
		User  struct {
			ID    int64  `json:"id"`
			Phone string `json:"phone"`
		} `json:"user"`
	}
	if err := json.Unmarshal(env.Data, &regResp); err != nil {
		t.Fatalf("decode register: %v", err)
	}
	if regResp.Token == "" || regResp.User.Phone != "+9647701234567" {
		t.Fatalf("unexpected register response: %+v", regResp)
	}

	// Duplicate register -> 409
	status, env = doJSON(t, app, http.MethodPost, "/api/v2/auth/register", "", map[string]any{
		"full_name": "علي مكرر",
		"shop_name": "متجر",
		"phone":     "07701234567",
		"email":     "ali@example.com",
		"password":  "Secret123!",
	})
	if status != http.StatusConflict || env.OK {
		t.Fatalf("duplicate register expected 409 ok=false, got %d %+v", status, env)
	}

	// 3. Login + /me
	status, env = doJSON(t, app, http.MethodPost, "/api/v2/auth/login", "", map[string]any{
		"email":    "ali@example.com",
		"password": "Secret123!",
	})
	if status != http.StatusOK || !env.OK {
		t.Fatalf("login expected 200, got %d %+v", status, env)
	}
	var loginResp struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(env.Data, &loginResp)
	token1 := loginResp.Token

	status, env = doJSON(t, app, http.MethodGet, "/api/v2/auth/me", token1, nil)
	if status != http.StatusOK || !env.OK {
		t.Fatalf("auth/me expected 200, got %d %+v", status, env)
	}

	// 4. Create debt & idempotent retry with SAME client_id
	debtClientID := uuid.NewString()
	status, env = doJSON(t, app, http.MethodPost, "/api/v2/debts", token1, map[string]any{
		"client_id":          debtClientID,
		"customer_name":      "أحمد كريم",
		"customer_phone":     "07801112233",
		"item_title":         "هاتف سامسونج A55",
		"total_amount":       500000,
		"down_payment":       100000,
		"installment_amount": 100000,
		"due_date":           "2027-01-15",
		"notes":              "أربع أقساط شهرية",
	})
	if status != http.StatusCreated || !env.OK {
		t.Fatalf("create debt expected 201, got %d %+v", status, env)
	}
	var debtResp struct {
		Debt struct {
			ID         int64  `json:"id"`
			ClientID   string `json:"client_id"`
			PaidAmount int64  `json:"paid_amount"`
			Status     string `json:"status"`
		} `json:"debt"`
	}
	_ = json.Unmarshal(env.Data, &debtResp)
	firstDebtID := debtResp.Debt.ID
	if debtResp.Debt.PaidAmount != 100000 || debtResp.Debt.Status != "active" {
		t.Fatalf("unexpected created debt: %+v", debtResp.Debt)
	}

	// Idempotent retry with SAME client_id (sending down_payment=0 must NOT wipe existing 100000!)
	status, env = doJSON(t, app, http.MethodPost, "/api/v2/debts", token1, map[string]any{
		"client_id":          debtClientID,
		"customer_name":      "أحمد كريم",
		"item_title":         "هاتف سامسونج A55",
		"total_amount":       500000,
		"down_payment":       0,
		"installment_amount": 100000,
		"due_date":           "2027-01-15",
	})
	if status != http.StatusOK || !env.OK {
		t.Fatalf("idempotent upsert expected 200, got %d %+v", status, env)
	}
	var retryDebtResp struct {
		Debt struct {
			ID         int64 `json:"id"`
			PaidAmount int64 `json:"paid_amount"`
		} `json:"debt"`
	}
	_ = json.Unmarshal(env.Data, &retryDebtResp)
	if retryDebtResp.Debt.ID != firstDebtID || retryDebtResp.Debt.PaidAmount != 100000 {
		t.Fatalf("idempotent retry corrupted debt: first=%d retry=%+v", firstDebtID, retryDebtResp.Debt)
	}
	var debtRowCount int
	if err := pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM debts WHERE user_id = $1`, regResp.User.ID).Scan(&debtRowCount); err != nil {
		t.Fatalf("count debts: %v", err)
	}
	if debtRowCount != 1 {
		t.Fatalf("expected strictly 1 row in debts after retry, got %d", debtRowCount)
	}

	// 5. Record payment atomically + idempotent retry with SAME payment client_id
	payClientID := uuid.NewString()
	status, env = doJSON(t, app, http.MethodPost, "/api/v2/debts/"+debtClientID+"/payments", token1, map[string]any{
		"client_id": payClientID,
		"amount":    150000,
		"note":      "القسط الأول",
	})
	if status != http.StatusCreated || !env.OK {
		t.Fatalf("add payment expected 201, got %d %+v", status, env)
	}
	var payResp struct {
		Debt struct {
			PaidAmount      int64 `json:"paid_amount"`
			RemainingAmount int64 `json:"remaining_amount"`
		} `json:"debt"`
	}
	_ = json.Unmarshal(env.Data, &payResp)
	if payResp.Debt.PaidAmount != 250000 || payResp.Debt.RemainingAmount != 250000 {
		t.Fatalf("unexpected balances after payment: %+v", payResp.Debt)
	}

	// Retry same payment UUID -> paid_amount MUST stay 250000!
	status, env = doJSON(t, app, http.MethodPost, "/api/v2/debts/"+debtClientID+"/payments", token1, map[string]any{
		"client_id": payClientID,
		"amount":    150000,
		"note":      "القسط الأول",
	})
	if status != http.StatusCreated || !env.OK {
		t.Fatalf("retry payment expected 201, got %d %+v", status, env)
	}
	_ = json.Unmarshal(env.Data, &payResp)
	if payResp.Debt.PaidAmount != 250000 {
		t.Fatalf("payment retry double-counted paid_amount! got %d", payResp.Debt.PaidAmount)
	}

	// 6. Fresh login -> GET /api/v2/debts verifies exact persisted debt & payments
	status, env = doJSON(t, app, http.MethodPost, "/api/v2/auth/login", "", map[string]any{
		"identifier": "07701234567",
		"password":   "Secret123!",
	})
	if status != http.StatusOK || !env.OK {
		t.Fatalf("fresh login via phone expected 200, got %d %+v", status, env)
	}
	_ = json.Unmarshal(env.Data, &loginResp)
	freshToken := loginResp.Token

	status, env = doJSON(t, app, http.MethodGet, "/api/v2/debts", freshToken, nil)
	if status != http.StatusOK || !env.OK {
		t.Fatalf("list debts expected 200, got %d %+v", status, env)
	}
	var listResp struct {
		Debts []struct {
			ClientID        string `json:"client_id"`
			PaidAmount      int64  `json:"paid_amount"`
			RemainingAmount int64  `json:"remaining_amount"`
			Payments        []any  `json:"payments"`
		} `json:"debts"`
	}
	_ = json.Unmarshal(env.Data, &listResp)
	if len(listResp.Debts) != 1 || listResp.Debts[0].PaidAmount != 250000 || listResp.Debts[0].RemainingAmount != 250000 || len(listResp.Debts[0].Payments) != 2 {
		t.Fatalf("unexpected fresh login debts: %+v", listResp.Debts)
	}

	// 7. PUT update debt
	status, env = doJSON(t, app, http.MethodPut, "/api/v2/debts/"+debtClientID, freshToken, map[string]any{
		"notes": "تم تحديث الملاحظة",
	})
	if status != http.StatusOK || !env.OK {
		t.Fatalf("update debt expected 200, got %d %+v", status, env)
	}

	// 8. Cross-user isolation: second user cannot access/update/pay/delete user 1's debt
	status, env = doJSON(t, app, http.MethodPost, "/api/v2/auth/register", "", map[string]any{
		"full_name": "مستخدم ثاني",
		"shop_name": "محل آخر",
		"phone":     "07509998877",
		"email":     "other@example.com",
		"password":  "Secret123!",
	})
	if status != http.StatusCreated {
		t.Fatalf("register user 2 expected 201, got %d", status)
	}
	var u2 struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(env.Data, &u2)

	for _, tc := range []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodPut, "/api/v2/debts/" + debtClientID, map[string]any{"notes": "hack"}},
		{http.MethodPost, "/api/v2/debts/" + debtClientID + "/payments", map[string]any{"client_id": uuid.NewString(), "amount": 1000}},
		{http.MethodDelete, "/api/v2/debts/" + debtClientID, nil},
		{http.MethodGet, "/api/v2/debts/" + debtClientID + "/payments", nil},
	} {
		st, _ := doJSON(t, app, tc.method, tc.path, u2.Token, tc.body)
		if st != http.StatusNotFound {
			t.Fatalf("cross-tenant %s %s expected 404, got %d", tc.method, tc.path, st)
		}
	}

	// 9. Soft delete ONLY — verify row still exists in PostgreSQL with deleted_at IS NOT NULL
	status, env = doJSON(t, app, http.MethodDelete, "/api/v2/debts/"+debtClientID, freshToken, nil)
	if status != http.StatusOK || !env.OK {
		t.Fatalf("soft delete expected 200, got %d %+v", status, env)
	}

	// Default GET excludes deleted debt
	status, env = doJSON(t, app, http.MethodGet, "/api/v2/debts", freshToken, nil)
	_ = json.Unmarshal(env.Data, &listResp)
	if status != http.StatusOK || len(listResp.Debts) != 0 {
		t.Fatalf("expected 0 active debts after soft delete, got %+v", listResp.Debts)
	}

	// include_deleted=true returns it
	status, env = doJSON(t, app, http.MethodGet, "/api/v2/debts?include_deleted=true", freshToken, nil)
	_ = json.Unmarshal(env.Data, &listResp)
	if status != http.StatusOK || len(listResp.Debts) != 1 {
		t.Fatalf("expected 1 debt with include_deleted=true, got %+v", listResp.Debts)
	}

	// Direct SQL check confirms physical row still exists with deleted_at NOT NULL
	var deletedAt *time.Time
	if err := pool.QueryRow(context.Background(), `SELECT deleted_at FROM debts WHERE client_id = $1`, debtClientID).Scan(&deletedAt); err != nil {
		t.Fatalf("physical debt row missing after soft delete! err=%v", err)
	}
	if deletedAt == nil {
		t.Fatal("expected deleted_at IS NOT NULL after soft delete")
	}
}
