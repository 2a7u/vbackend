package server_test

import (
	"bytes"
	"compress/gzip"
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
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"venus_backend/internal/backups"
	"venus_backend/internal/config"
	"venus_backend/internal/db"
	"venus_backend/internal/server"
	"venus_backend/internal/vault"
)

func startPhase4PG(t *testing.T) (*pgxpool.Pool, func()) {
	t.Helper()
	tmpDir, err := os.MkdirTemp("", "venus_p4_pg_*")
	if err != nil {
		t.Fatalf("mkdtemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(tmpDir) })

	epg := embeddedpostgres.NewDatabase(
		embeddedpostgres.DefaultConfig().
			Username("venus_p4_test").
			Password("venus_p4_pwd").
			Database("venus_p4_db").
			Port(9880).
			DataPath(filepath.Join(tmpDir, "data")).
			RuntimePath(filepath.Join(tmpDir, "runtime")).
			BinariesPath(filepath.Join(tmpDir, "bin")).
			Logger(nil),
	)
	if err := epg.Start(); err != nil {
		t.Fatalf("start embedded postgres: %v", err)
	}
	dsn := "postgres://venus_p4_test:venus_p4_pwd@127.0.0.1:9880/venus_p4_db?sslmode=disable"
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

func TestPhase4AdminAndBackupsLifecycle(t *testing.T) {
	pool, cleanup := startPhase4PG(t)
	defer cleanup()

	// Mock private R2 backup sink Worker
	var uploadedKey string
	var uploadedBytes []byte
	mockR2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-backup-tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/backups/") {
			uploadedKey = r.URL.Path
			uploadedBytes, _ = io.ReadAll(r.Body)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
			return
		}
		if r.Method == http.MethodGet && r.URL.Path == "/backups" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"objects":[{"key":"` + uploadedKey + `"}]}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer mockR2.Close()

	app := server.New(pool, config.Config{
		Port:                 "8080",
		JWTSecret:            "v2-clean-phase4-integration-secret!",
		JWTTTL:               24 * time.Hour,
		CORSOrigins:          "*",
		VoucherEncryptionKey: vault.GenerateTestKeyHex(),
		BackupWorkerURL:      mockR2.URL,
		BackupIngestToken:    "test-backup-tok",
		AppReleaseVersion:    "2.0.0",
		AppReleaseBuild:      "1",
		AppReleaseDate:       "2026-12-31",
		AppArm64URL:          "https://dl.urukiq.com/venus-pos-arm64-v8a.apk",
		AppArm32URL:          "https://dl.urukiq.com/venus-pos-armeabi-v7a.apk",
		AppArm64Size:         "24.6 MB",
	})

	// Seed internal system account (MUST be excluded from stats & subscriber list!)
	sysHash, _ := bcrypt.GenerateFromPassword([]byte("SysPass123!"), bcrypt.MinCost)
	_, err := pool.Exec(context.Background(),
		`INSERT INTO users (full_name, shop_name, phone, email, password_hash, role, wallet_balance)
		 VALUES ('System Settlement', 'Internal', '+9647700000001', 'settlement@venus.internal', $1, 'system', -999999)`,
		string(sysHash),
	)
	if err != nil {
		t.Fatalf("seed system account: %v", err)
	}

	// Seed admin account
	admHash, _ := bcrypt.GenerateFromPassword([]byte("AdminPass123!"), bcrypt.MinCost)
	_, err = pool.Exec(context.Background(),
		`INSERT INTO users (full_name, shop_name, phone, email, password_hash, role)
		 VALUES ('Platform Admin', 'VENUS HQ', '+9647700000002', 'admin@example.com', $1, 'admin')`,
		string(admHash),
	)
	if err != nil {
		t.Fatalf("seed admin account: %v", err)
	}

	// Register regular subscriber
	st, env := doJSON(t, app, http.MethodPost, "/api/v2/auth/register", "", map[string]any{
		"full_name": "زيد علي",
		"shop_name": "مكتب زيد",
		"phone":     "07722334455",
		"email":     "zaid@p4.local",
		"password":  "Secret123!",
	})
	if st != http.StatusCreated || !env.OK {
		t.Fatalf("register subscriber failed: %d %+v", st, env)
	}
	var regData struct {
		Token string `json:"token"`
		User  struct {
			ID int64 `json:"id"`
		} `json:"user"`
	}
	_ = json.Unmarshal(env.Data, &regData)
	subToken := regData.Token
	subID := regData.User.ID

	// 1. Non-admin MUST receive 403 on /api/v2/admin/*
	st, env = doJSON(t, app, http.MethodGet, "/api/v2/admin/stats", subToken, nil)
	if st != http.StatusForbidden {
		t.Fatalf("expected 403 for subscriber on admin stats, got %d %+v", st, env)
	}

	// Login as admin
	st, env = doJSON(t, app, http.MethodPost, "/api/v2/auth/login", "", map[string]any{
		"identifier": "admin@example.com",
		"password":   "AdminPass123!",
	})
	if st != http.StatusOK || !env.OK {
		t.Fatalf("admin login failed: %d %+v", st, env)
	}
	var admLogin struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(env.Data, &admLogin)
	admToken := admLogin.Token

	// 2a. Tab 1 Stats excludes system account (-999999 must NOT distort total_wallet_balance!)
	st, env = doJSON(t, app, http.MethodGet, "/api/v2/admin/stats", admToken, nil)
	if st != http.StatusOK || !env.OK {
		t.Fatalf("admin stats failed: %d %+v", st, env)
	}
	var stats struct {
		TotalSubscribers   int64 `json:"total_subscribers"`
		TotalWalletBalance int64 `json:"total_wallet_balance"`
	}
	_ = json.Unmarshal(env.Data, &stats)
	if stats.TotalSubscribers != 1 || stats.TotalWalletBalance != 0 {
		t.Fatalf("system account leaked into stats! got %+v", stats)
	}

	// 2b. Tab 2 Users list excludes @venus.internal & supports device lock
	st, env = doJSON(t, app, http.MethodGet, "/api/v2/admin/users", admToken, nil)
	if st != http.StatusOK || strings.Contains(string(env.Data), "venus.internal") {
		t.Fatalf("internal account leaked into /admin/users! %s", string(env.Data))
	}
	st, _ = doJSON(t, app, http.MethodPost, "/api/v2/admin/users/"+itoa(subID)+"/device-lock", admToken, map[string]any{
		"locked": true,
	})
	if st != http.StatusOK {
		t.Fatalf("device lock failed: %d", st)
	}

	// 2c. Tab 3 Activation codes batch generator
	st, env = doJSON(t, app, http.MethodPost, "/api/v2/admin/activation-codes", admToken, map[string]any{
		"plan_key": "plus",
		"count":    3,
	})
	if st != http.StatusCreated || !env.OK {
		t.Fatalf("generate codes failed: %d %+v", st, env)
	}

	// 2d. Tab 4 Wallet adjust credit atomically
	st, env = doJSON(t, app, http.MethodPost, "/api/v2/admin/wallets/"+itoa(subID)+"/adjust", admToken, map[string]any{
		"direction": "credit",
		"amount":    15000,
		"note":      "اختبار شحن إداري",
	})
	if st != http.StatusOK || !env.OK {
		t.Fatalf("wallet adjust failed: %d %+v", st, env)
	}

	// 2e. Tab 5 Create card + encrypted voucher upload + subscriber purchase round-trip
	st, env = doJSON(t, app, http.MethodPost, "/api/v2/admin/cards", admToken, map[string]any{
		"provider_key":    "zain_iq",
		"category":        "اتصالات",
		"title":           "زين 10,000",
		"wholesale_price": 9700,
		"retail_price":    10000,
		"is_popular":      true,
	})
	if st != http.StatusCreated || !env.OK {
		t.Fatalf("create card failed: %d %+v", st, env)
	}
	var cardCreated struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(env.Data, &cardCreated)

	plainPin := "4455-6677-8899-0011"
	st, env = doJSON(t, app, http.MethodPost, "/api/v2/admin/vouchers/upload", admToken, map[string]any{
		"card_id": cardCreated.ID,
		"vouchers": []map[string]string{
			{"serial_number": "SN-ADM-1", "pin": plainPin},
		},
	})
	if st != http.StatusCreated || !env.OK {
		t.Fatalf("upload vouchers failed: %d %+v", st, env)
	}

	// Ensure stored DB row is ciphertext (NOT plaintext!)
	var storedPin string
	_ = pool.QueryRow(context.Background(), `SELECT pin_encrypted FROM vouchers WHERE card_id = $1`, cardCreated.ID).Scan(&storedPin)
	if !strings.HasPrefix(storedPin, "v1:") || strings.Contains(storedPin, "4455-6677") {
		t.Fatalf("voucher PIN stored insecurely: %q", storedPin)
	}

	// 2f. Tab 6 Announcement create
	st, env = doJSON(t, app, http.MethodPost, "/api/v2/admin/announcements", admToken, map[string]any{
		"title": "تحديث مهم",
		"body":  "إصدار جديد متاح الآن",
	})
	if st != http.StatusCreated || !env.OK {
		t.Fatalf("create announcement failed: %d %+v", st, env)
	}

	// 2g. Tab 7 Config saves maintenance_message as clean string (never [object Object])
	st, env = doJSON(t, app, http.MethodPut, "/api/v2/admin/config", admToken, map[string]any{
		"maintenance_mode":    false,
		"maintenance_message": map[string]any{"message": "صيانة مجدولة لمدة 10 دقائق"},
	})
	if st != http.StatusOK || !env.OK {
		t.Fatalf("update config failed: %d %+v", st, env)
	}
	var cfgOut struct {
		MaintenanceMessage string `json:"maintenance_message"`
	}
	_ = json.Unmarshal(env.Data, &cfgOut)
	if cfgOut.MaintenanceMessage != "صيانة مجدولة لمدة 10 دقائق" {
		t.Fatalf("expected clean string maintenance_message, got %q", cfgOut.MaintenanceMessage)
	}

	// 2h. Public remote config defaults to Zain=true, Asiacell=false, Korek=false & updates live
	st, env = doJSON(t, app, http.MethodGet, "/api/v2/config/public", "", nil)
	if st != http.StatusOK || !env.OK {
		t.Fatalf("GET /api/v2/config/public failed: %d %+v", st, env)
	}
	var pubCfg struct {
		Carriers struct {
			Zain     bool `json:"zain"`
			Asiacell bool `json:"asiacell"`
			Korek    bool `json:"korek"`
		} `json:"carriers"`
		Debts struct {
			DefaultMonths        int `json:"default_months"`
			RoundInstallmentStep int `json:"round_installment_step"`
		} `json:"debts"`
	}
	_ = json.Unmarshal(env.Data, &pubCfg)
	if !pubCfg.Carriers.Zain || pubCfg.Carriers.Asiacell || pubCfg.Carriers.Korek {
		t.Fatalf("expected default carriers zain=true, asiacell=false, korek=false, got %+v", pubCfg.Carriers)
	}
	if pubCfg.Debts.DefaultMonths != 6 || pubCfg.Debts.RoundInstallmentStep != 250 {
		t.Fatalf("expected default debts months=6 step=250, got %+v", pubCfg.Debts)
	}
	st, _ = doJSON(t, app, http.MethodPut, "/api/v2/admin/config", admToken, map[string]any{
		"carriers": map[string]bool{"zain": true, "asiacell": true, "korek": false},
	})
	if st != http.StatusOK {
		t.Fatalf("PUT carriers config failed: %d", st)
	}
	st, env = doJSON(t, app, http.MethodGet, "/api/v2/config/public", "", nil)
	_ = json.Unmarshal(env.Data, &pubCfg)
	if !pubCfg.Carriers.Asiacell || pubCfg.Carriers.Korek {
		t.Fatalf("expected updated carriers asiacell=true, korek=false, got %+v", pubCfg.Carriers)
	}
	// Reset back to default (asiacell=false, korek=false)
	_, _ = doJSON(t, app, http.MethodPut, "/api/v2/admin/config", admToken, map[string]any{
		"carriers": map[string]bool{"zain": true, "asiacell": false, "korek": false},
	})

	// 3. Nightly R2 Backup upload + list verification (gzipped JSON excludes password_hash & keeps pin_encrypted!)
	st, env = doJSON(t, app, http.MethodPost, "/api/v2/admin/backups/run-nightly", admToken, nil)
	if st != http.StatusOK || !env.OK || !strings.HasPrefix(uploadedKey, "/backups/") {
		t.Fatalf("nightly backup failed: %d %+v key=%q", st, env, uploadedKey)
	}
	gr, err := gzip.NewReader(bytes.NewReader(uploadedBytes))
	if err != nil {
		t.Fatalf("gunzip backup: %v", err)
	}
	rawSnap, _ := io.ReadAll(gr)
	_ = gr.Close()
	if strings.Contains(string(rawSnap), "password_hash") || strings.Contains(string(rawSnap), plainPin) {
		t.Fatalf("SECURITY FAILURE: backup leaked password_hash or plaintext PIN")
	}
	var parsedSnap backups.SnapshotPayload
	if err := json.Unmarshal(rawSnap, &parsedSnap); err != nil {
		t.Fatalf("parse backup JSON: %v", err)
	}
	if parsedSnap.Counts["users"] < 2 || parsedSnap.Counts["vouchers"] != 1 {
		t.Fatalf("unexpected backup counts: %+v", parsedSnap.Counts)
	}

	st, env = doJSON(t, app, http.MethodGet, "/api/v2/admin/backups/r2", admToken, nil)
	if st != http.StatusOK || !env.OK {
		t.Fatalf("list R2 backups failed: %d %+v", st, env)
	}

	// 4. Host isolation checks (v.urukiq.com / vapi.urukiq.com / console.urukiq.com)
	reqV := httptest.NewRequest(http.MethodGet, "https://v.urukiq.com/console", nil)
	reqV.Host = "v.urukiq.com"
	respV, err := app.Test(reqV, 5000)
	if err != nil {
		t.Fatalf("v.urukiq.com /console failed: %v", err)
	}
	if respV.StatusCode != http.StatusOK || !strings.Contains(respV.Header.Get("Cache-Control"), "no-store") {
		t.Fatalf("expected 200 + no-store on v.urukiq.com/console, got %d %q", respV.StatusCode, respV.Header.Get("Cache-Control"))
	}
	_ = respV.Body.Close()

	reqAPI := httptest.NewRequest(http.MethodGet, "https://vapi.urukiq.com/console", nil)
	reqAPI.Host = "vapi.urukiq.com"
	respAPI, err := app.Test(reqAPI, 5000)
	if err != nil {
		t.Fatalf("vapi.urukiq.com /console failed: %v", err)
	}
	if respAPI.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 on vapi.urukiq.com/console, got %d", respAPI.StatusCode)
	}
	_ = respAPI.Body.Close()

	reqLegacy := httptest.NewRequest(http.MethodGet, "https://console.urukiq.com/console", nil)
	reqLegacy.Host = "console.urukiq.com"
	respLegacy, err := app.Test(reqLegacy, 5000)
	if err != nil {
		t.Fatalf("console.urukiq.com failed: %v", err)
	}
	if respLegacy.StatusCode != http.StatusMovedPermanently || respLegacy.Header.Get("Location") != "https://v.urukiq.com/console" {
		t.Fatalf("expected 301 -> https://v.urukiq.com/console, got %d %q", respLegacy.StatusCode, respLegacy.Header.Get("Location"))
	}
	_ = respLegacy.Body.Close()
}

func itoa(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
