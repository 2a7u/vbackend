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
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"venus_backend/internal/config"
	"venus_backend/internal/db"
	"venus_backend/internal/server"
	"venus_backend/internal/vault"
)

func startPhase3PG(t *testing.T) (*pgxpool.Pool, func()) {
	t.Helper()
	tmpDir, err := os.MkdirTemp("", "venus_p3_pg_*")
	if err != nil {
		t.Fatalf("mkdtemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(tmpDir) })

	epg := embeddedpostgres.NewDatabase(
		embeddedpostgres.DefaultConfig().
			Username("venus_p3_test").
			Password("venus_p3_pwd").
			Database("venus_p3_db").
			Port(9879).
			DataPath(filepath.Join(tmpDir, "data")).
			RuntimePath(filepath.Join(tmpDir, "runtime")).
			BinariesPath(filepath.Join(tmpDir, "bin")).
			Logger(nil),
	)
	if err := epg.Start(); err != nil {
		t.Fatalf("start embedded postgres: %v", err)
	}
	dsn := "postgres://venus_p3_test:venus_p3_pwd@127.0.0.1:9879/venus_p3_db?sslmode=disable"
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

func TestPhase3CardsWalletSubscriptionsLifecycle(t *testing.T) {
	pool, cleanup := startPhase3PG(t)
	defer cleanup()

	vaultKeyHex := vault.GenerateTestKeyHex()
	zcSecret := "zaincash-phase3-test-signing-secret-xyz"
	vc, err := vault.New(vaultKeyHex)
	if err != nil {
		t.Fatalf("vault.New: %v", err)
	}

	// Default server with ALLOW_ZAINCASH_SIMULATOR=false (fail-closed!)
	app := server.New(pool, config.Config{
		Port:                   "8080",
		JWTSecret:              "v2-clean-phase3-integration-secret!",
		JWTTTL:                 24 * time.Hour,
		CORSOrigins:            "*",
		VoucherEncryptionKey:   vaultKeyHex,
		ZainCashSecret:         zcSecret,
		AllowZainCashSimulator: false,
	})

	// Register User A (should get automatic 7-day trial!)
	st, env := doJSON(t, app, http.MethodPost, "/api/v2/auth/register", "", map[string]any{
		"full_name": "مصطفى كامل",
		"shop_name": "مكتب القمر",
		"phone":     "07711223344",
		"email":     "mustafa@p3.local",
		"password":  "Secret123!",
	})
	if st != http.StatusCreated || !env.OK {
		t.Fatalf("register failed: %d %+v", st, env)
	}
	var regOut struct {
		Token string `json:"token"`
		User  struct {
			ID                    int64      `json:"id"`
			PlanKey               string     `json:"plan_key"`
			SubscriptionExpiresAt *time.Time `json:"subscription_expires_at"`
		} `json:"user"`
	}
	_ = json.Unmarshal(env.Data, &regOut)
	token := regOut.Token
	uid := regOut.User.ID
	if regOut.User.PlanKey != "trial" || regOut.User.SubscriptionExpiresAt == nil {
		t.Fatalf("expected 7-day free trial on register, got plan=%q exp=%v", regOut.User.PlanKey, regOut.User.SubscriptionExpiresAt)
	}

	// Seed 1 digital card & 1 AES-256-GCM encrypted voucher in DB
	var cardID int64
	err = pool.QueryRow(context.Background(),
		`INSERT INTO digital_cards (client_id, provider_key, category, title, cost_amount, sell_amount, is_popular, sort_order)
		 VALUES ($1, 'zain_iq', 'اتصالات', 'زين العراق 5,000 د.ع', 4850, 5000, TRUE, 1)
		 RETURNING id`,
		uuid.New(),
	).Scan(&cardID)
	if err != nil {
		t.Fatalf("seed card: %v", err)
	}

	plainPIN := "9988-7766-5544-3322"
	encPIN, err := vc.Encrypt(plainPIN)
	if err != nil {
		t.Fatalf("encrypt PIN: %v", err)
	}
	var voucherID int64
	err = pool.QueryRow(context.Background(),
		`INSERT INTO vouchers (client_id, card_id, serial_number, pin_encrypted, cost_amount, sell_amount)
		 VALUES ($1, $2, 'SN-ZAIN-0001', $3, 4850, 5000)
		 RETURNING id`,
		uuid.New(), cardID, encPIN,
	).Scan(&voucherID)
	if err != nil {
		t.Fatalf("seed voucher: %v", err)
	}

	// 1. Verify stored voucher PIN in PostgreSQL is AES-256-GCM ciphertext (NOT plaintext!)
	var storedPin string
	if err := pool.QueryRow(context.Background(), `SELECT pin_encrypted FROM vouchers WHERE id = $1`, voucherID).Scan(&storedPin); err != nil {
		t.Fatalf("read stored pin: %v", err)
	}
	if storedPin == plainPIN || strings.Contains(storedPin, "9988-7766") || !strings.HasPrefix(storedPin, "v1:") {
		t.Fatalf("SECURITY FAILURE: voucher PIN is not properly encrypted: %q", storedPin)
	}

	// 3. Insufficient balance returns 400 and leaves voucher available
	lowPurchaseCID := uuid.New().String()
	st, env = doJSON(t, app, http.MethodPost, "/api/v2/cards/purchase", token, map[string]any{
		"client_id": lowPurchaseCID,
		"card_id":   cardID,
	})
	if st != http.StatusBadRequest || env.Code != "insufficient_balance" {
		t.Fatalf("expected 400 insufficient_balance, got %d %+v", st, env)
	}
	var vStatus string
	_ = pool.QueryRow(context.Background(), `SELECT status FROM vouchers WHERE id = $1`, voucherID).Scan(&vStatus)
	if vStatus != "available" {
		t.Fatalf("voucher should remain available on insufficient_balance, got %q", vStatus)
	}

	// 5. Fail-closed ZainCash simulator returns 403 / 503 when ALLOW_ZAINCASH_SIMULATOR=false
	st, env = doJSON(t, app, http.MethodPost, "/api/v2/payments/zaincash/simulator", "", map[string]any{
		"order_id": uuid.New().String(),
		"status":   "success",
	})
	if st != http.StatusForbidden || env.Code != "simulator_disabled" {
		t.Fatalf("expected 403 simulator_disabled, got %d %+v", st, env)
	}

	// Init without live creds & simulator disabled -> 503 zaincash_unavailable
	topupOrderCID := uuid.New().String()
	st, env = doJSON(t, app, http.MethodPost, "/api/v2/payments/zaincash/init", token, map[string]any{
		"client_id":  topupOrderCID,
		"purpose":    "wallet_topup",
		"amount_iqd": 20000,
	})
	if st != http.StatusServiceUnavailable || env.Code != "zaincash_unavailable" {
		t.Fatalf("expected 503 zaincash_unavailable, got %d %+v", st, env)
	}

	// Unsigned / forged webhook rejected with 401
	st, env = doJSON(t, app, http.MethodPost, "/api/v2/payments/zaincash/webhook", "", map[string]any{
		"token": "not-a-valid-jwt",
	})
	if st != http.StatusUnauthorized {
		t.Fatalf("expected 401 on invalid webhook token, got %d %+v", st, env)
	}

	// 6a. Strict ZainCash isolation: wallet_topup credits ONLY wallet_balance (subscription expiry unchanged!)
	var expiryBeforeTopup time.Time
	_ = pool.QueryRow(context.Background(), `SELECT subscription_expires_at FROM users WHERE id = $1`, uid).Scan(&expiryBeforeTopup)

	signZC := func(orderID, txID, status string) string {
		tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"orderid": orderID,
			"id":      txID,
			"status":  status,
			"iat":     time.Now().UTC().Unix(),
			"exp":     time.Now().UTC().Add(time.Hour).Unix(),
		})
		s, err := tok.SignedString([]byte(zcSecret))
		if err != nil {
			t.Fatalf("sign ZC token: %v", err)
		}
		return s
	}

	st, env = doJSON(t, app, http.MethodPost, "/api/v2/payments/zaincash/webhook", "", map[string]any{
		"token": signZC(topupOrderCID, "ZC-TX-TOPUP-1", "success"),
	})
	if st != http.StatusOK || !env.OK {
		t.Fatalf("topup webhook failed: %d %+v", st, env)
	}
	// Duplicate webhook MUST be idempotent (no double credit)
	st, _ = doJSON(t, app, http.MethodPost, "/api/v2/payments/zaincash/webhook", "", map[string]any{
		"token": signZC(topupOrderCID, "ZC-TX-TOPUP-1", "success"),
	})
	if st != http.StatusOK {
		t.Fatalf("duplicate topup webhook expected 200, got %d", st)
	}
	var balAfterTopup int64
	var expiryAfterTopup time.Time
	_ = pool.QueryRow(context.Background(), `SELECT wallet_balance, subscription_expires_at FROM users WHERE id = $1`, uid).Scan(&balAfterTopup, &expiryAfterTopup)
	if balAfterTopup != 20000 {
		t.Fatalf("expected wallet_balance=20000 after topup (and idempotent replay), got %d", balAfterTopup)
	}
	if !expiryAfterTopup.Equal(expiryBeforeTopup) {
		t.Fatalf("ISOLATION VIOLATION: wallet_topup changed subscription_expires_at! before=%v after=%v", expiryBeforeTopup, expiryAfterTopup)
	}

	// 6b. Strict ZainCash isolation: subscription extends ONLY subscription_expires_at (wallet_balance unchanged!)
	subOrderCID := uuid.New().String()
	st, env = doJSON(t, app, http.MethodPost, "/api/v2/payments/zaincash/init", token, map[string]any{
		"client_id": subOrderCID,
		"purpose":   "subscription",
		"plan_key":  "super_economy",
	})
	if st != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 for unconfigured live init, got %d %+v", st, env)
	}
	st, env = doJSON(t, app, http.MethodPost, "/api/v2/payments/zaincash/webhook", "", map[string]any{
		"token": signZC(subOrderCID, "ZC-TX-SUB-1", "success"),
	})
	if st != http.StatusOK || !env.OK {
		t.Fatalf("subscription webhook failed: %d %+v", st, env)
	}
	var balAfterSub int64
	var expiryAfterSub time.Time
	_ = pool.QueryRow(context.Background(), `SELECT wallet_balance, subscription_expires_at FROM users WHERE id = $1`, uid).Scan(&balAfterSub, &expiryAfterSub)
	if balAfterSub != 20000 {
		t.Fatalf("ISOLATION VIOLATION: subscription webhook changed wallet_balance! got %d", balAfterSub)
	}
	if expiryAfterSub.Sub(expiryAfterTopup) < 29*24*time.Hour {
		t.Fatalf("expected +30 days extension on subscription webhook, got delta=%v", expiryAfterSub.Sub(expiryAfterTopup))
	}

	// 2. Atomic idempotent voucher purchase with same client_id
	purchaseCID := uuid.New().String()
	st, env = doJSON(t, app, http.MethodPost, "/api/v2/cards/purchase", token, map[string]any{
		"client_id": purchaseCID,
		"card_id":   cardID,
	})
	if st != http.StatusCreated || !env.OK {
		t.Fatalf("purchase failed: %d %+v", st, env)
	}
	var p1 struct {
		Sale struct {
			PinCode      string `json:"pin_code"`
			ProfitAmount int64  `json:"profit_amount"`
		} `json:"sale"`
		WalletBalance int64 `json:"wallet_balance"`
		Idempotent    bool  `json:"idempotent"`
	}
	_ = json.Unmarshal(env.Data, &p1)
	if p1.Sale.PinCode != plainPIN || p1.Sale.ProfitAmount != 150 || p1.WalletBalance != 15150 || p1.Idempotent {
		t.Fatalf("unexpected first purchase response: %+v", p1)
	}

	// Retry SAME client_id -> returns exact same PIN without double-deducting!
	st, env = doJSON(t, app, http.MethodPost, "/api/v2/cards/purchase", token, map[string]any{
		"client_id": purchaseCID,
		"card_id":   cardID,
	})
	if st != http.StatusOK || !env.OK {
		t.Fatalf("idempotent retry failed: %d %+v", st, env)
	}
	var p2 struct {
		Sale struct {
			PinCode string `json:"pin_code"`
		} `json:"sale"`
		WalletBalance int64 `json:"wallet_balance"`
		Idempotent    bool  `json:"idempotent"`
	}
	_ = json.Unmarshal(env.Data, &p2)
	if !p2.Idempotent || p2.Sale.PinCode != plainPIN || p2.WalletBalance != 15150 {
		t.Fatalf("expected idempotent replay with unchanged wallet=15150, got %+v", p2)
	}

	// 4. Activation code redeems once and rejects second use (409)
	_, err = pool.Exec(context.Background(),
		`INSERT INTO activation_codes (client_id, code, plan_key, duration_days, price_amount)
		 VALUES ($1, 'VENUS-PLUS-TEST1', 'plus', 180, 55000)`,
		uuid.New(),
	)
	if err != nil {
		t.Fatalf("seed activation code: %v", err)
	}
	st, env = doJSON(t, app, http.MethodPost, "/api/v2/subscriptions/redeem", token, map[string]any{
		"code": "venus-plus-test1",
	})
	if st != http.StatusOK || !env.OK {
		t.Fatalf("redeem failed: %d %+v", st, env)
	}
	st, env = doJSON(t, app, http.MethodPost, "/api/v2/subscriptions/redeem", token, map[string]any{
		"code": "VENUS-PLUS-TEST1",
	})
	if st != http.StatusConflict || env.Code != "code_already_used" {
		t.Fatalf("expected 409 code_already_used, got %d %+v", st, env)
	}

	// 7. Ledger summary accurately combines SIM profit (5000) + Card profit (150) - Expenses (1000) = 4150
	_, _ = doJSON(t, app, http.MethodPost, "/api/v2/sims/sales", token, map[string]any{
		"client_id":          uuid.New().String(),
		"carrier":            "zain",
		"bundle_name":        "كفو 15",
		"iccid":              "8996402000999888777",
		"sim_cost":           2000,
		"credit_loaded":      1500,
		"carrier_bonus":      1500,
		"carrier_commission": 0,
		"sale_price":         7000,
	})
	_, _ = doJSON(t, app, http.MethodPost, "/api/v2/expenses", token, map[string]any{
		"client_id": uuid.New().String(),
		"title":     "كهرباء",
		"amount":    1000,
	})

	st, env = doJSON(t, app, http.MethodGet, "/api/v2/ledger/summary?all=true", token, nil)
	if st != http.StatusOK || !env.OK {
		t.Fatalf("ledger summary failed: %d %+v", st, env)
	}
	var sum struct {
		GrossProfit   int64 `json:"gross_profit"`
		SimProfit     int64 `json:"sim_profit"`
		CardProfit    int64 `json:"card_profit"`
		TotalExpenses int64 `json:"total_expenses"`
		NetProfit     int64 `json:"net_profit"`
	}
	_ = json.Unmarshal(env.Data, &sum)
	if sum.SimProfit != 5000 || sum.CardProfit != 150 || sum.GrossProfit != 5150 || sum.TotalExpenses != 1000 || sum.NetProfit != 4150 {
		t.Fatalf("unexpected combined ledger summary: %+v", sum)
	}
}
