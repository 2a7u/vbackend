package backup

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// OperationalTables enumerates every table captured in the nightly R2 snapshot.
// Sensitive credentials (password_hash) are excluded via explicit column lists
// for users, and voucher PINs stay strictly AES-256-GCM encrypted.
var operationalTables = []struct {
	name  string
	query string
}{
	{
		name: "users",
		query: `SELECT id, merchant_id, email, full_name, store_name, phone, role, is_approved,
		               wallet_balance, credit_limit, wallet_status, status, plan_name,
		               subscription_ends_at, device_id, is_device_locked, created_at, updated_at
		        FROM users ORDER BY id ASC`,
	},
	{
		name:  "debt_contracts",
		query: `SELECT * FROM debt_contracts ORDER BY id ASC`,
	},
	{
		name:  "debt_payments",
		query: `SELECT * FROM debt_payments ORDER BY id ASC`,
	},
	{
		name:  "sim_inventory",
		query: `SELECT * FROM sim_inventory ORDER BY id ASC`,
	},
	{
		name:  "sim_sales",
		query: `SELECT * FROM sim_sales ORDER BY id ASC`,
	},
	{
		name:  "credit_sales",
		query: `SELECT * FROM credit_sales ORDER BY id ASC`,
	},
	{
		name:  "store_expenses",
		query: `SELECT * FROM store_expenses ORDER BY id ASC`,
	},
	{
		name:  "wallet_ledger",
		query: `SELECT * FROM wallet_ledger ORDER BY id ASC`,
	},
	{
		name:  "ledger_entries",
		query: `SELECT * FROM ledger_entries ORDER BY id ASC`,
	},
	{
		name:  "zaincash_transactions",
		query: `SELECT * FROM zaincash_transactions ORDER BY id ASC`,
	},
	{
		name:  "vouchers_vault",
		query: `SELECT id, user_id, brand_id, voucher_id, serial_number, pin_encrypted, nonce, key_version, pin_hmac, cost_price, selling_price, is_sold, sold_to_user_id, sold_to_store_name, sold_at, sold_price, status, created_at FROM vouchers_vault ORDER BY id ASC`,
	},
	{
		name:  "digital_cards",
		query: `SELECT * FROM digital_cards ORDER BY id ASC`,
	},
	{
		name:  "subscriptions",
		query: `SELECT * FROM subscriptions ORDER BY id ASC`,
	},
	{
		name:  "activation_codes",
		query: `SELECT * FROM activation_codes ORDER BY id ASC`,
	},
	{
		name:  "audit_logs",
		query: `SELECT * FROM audit_logs ORDER BY id ASC`,
	},
	{
		name:  "app_config",
		query: `SELECT * FROM app_config ORDER BY key ASC`,
	},
	{
		name:  "system_meta",
		query: `SELECT * FROM system_meta ORDER BY key ASC`,
	},
}

// SnapshotPayload is the uncompressed JSON envelope saved inside each .json.gz backup.
type SnapshotPayload struct {
	ExportedAt    string                       `json:"exported_at"`
	BaghdadDate   string                       `json:"baghdad_date"`
	SchemaVersion int64                        `json:"schema_version"`
	Counts        map[string]int               `json:"counts"`
	Tables        map[string][]json.RawMessage `json:"tables"`
}

// RunResult summarizes a completed nightly backup upload.
type RunResult struct {
	OK                bool           `json:"ok"`
	Key               string         `json:"key"`
	Filename          string         `json:"filename"`
	BaghdadDate       string         `json:"baghdad_date"`
	SchemaVersion     int64          `json:"schema_version"`
	UncompressedBytes int            `json:"uncompressed_bytes"`
	CompressedBytes   int            `json:"compressed_bytes"`
	SHA256            string         `json:"sha256"`
	Counts            map[string]int `json:"counts"`
	WorkerResponse    string         `json:"worker_response,omitempty"`
}

// Service generates full gzipped JSON snapshots and uploads them to the private
// Cloudflare R2 backup sink Worker (retention enforced server-side at 30 days).
type Service struct {
	Pool       *pgxpool.Pool
	HTTPClient *http.Client
	WorkerURL  string
	Token      string
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{
		Pool:       pool,
		HTTPClient: &http.Client{Timeout: 90 * time.Second},
		WorkerURL:  strings.TrimRight(strings.TrimSpace(os.Getenv("BACKUP_WORKER_URL")), "/"),
		Token:      strings.TrimSpace(os.Getenv("BACKUP_INGEST_TOKEN")),
	}
}

func (s *Service) baghdadLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Baghdad")
	if err != nil {
		return time.FixedZone("UTC+3", 3*3600)
	}
	return loc
}

// IsConfigured returns true when the R2 backup worker URL and ingest token are present.
func (s *Service) IsConfigured() bool {
	return s != nil && s.workerURL() != "" && s.token() != ""
}

func (s *Service) workerURL() string {
	if s != nil && s.WorkerURL != "" {
		return strings.TrimRight(s.WorkerURL, "/")
	}
	return strings.TrimRight(strings.TrimSpace(os.Getenv("BACKUP_WORKER_URL")), "/")
}

func (s *Service) token() string {
	if s != nil && s.Token != "" {
		return s.Token
	}
	return strings.TrimSpace(os.Getenv("BACKUP_INGEST_TOKEN"))
}

func (s *Service) httpClient() *http.Client {
	if s != nil && s.HTTPClient != nil {
		return s.HTTPClient
	}
	return &http.Client{Timeout: 90 * time.Second}
}

// BuildSnapshot exports all operational tables into a gzipped JSON payload.
func (s *Service) BuildSnapshot(ctx context.Context, now time.Time) (*SnapshotPayload, []byte, string, error) {
	if s == nil || s.Pool == nil {
		return nil, nil, "", fmt.Errorf("database pool is nil")
	}

	baghdadNow := now.In(s.baghdadLocation())
	dateStr := baghdadNow.Format("2006-01-02")

	var schemaVer int64
	_ = s.Pool.QueryRow(ctx, `SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).Scan(&schemaVer)

	snap := &SnapshotPayload{
		ExportedAt:    now.UTC().Format(time.RFC3339),
		BaghdadDate:   dateStr,
		SchemaVersion: schemaVer,
		Counts:        make(map[string]int, len(operationalTables)),
		Tables:        make(map[string][]json.RawMessage, len(operationalTables)),
	}

	for _, tbl := range operationalTables {
		var exists bool
		if err := s.Pool.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM pg_tables WHERE schemaname = 'public' AND tablename = $1)`,
			tbl.name,
		).Scan(&exists); err != nil {
			return nil, nil, "", fmt.Errorf("check table %s: %w", tbl.name, err)
		}
		if !exists {
			continue
		}

		q := fmt.Sprintf(`SELECT row_to_json(t) FROM (%s) t`, tbl.query)
		rows, err := s.Pool.Query(ctx, q)
		if err != nil {
			return nil, nil, "", fmt.Errorf("query %s: %w", tbl.name, err)
		}

		list := make([]json.RawMessage, 0)
		for rows.Next() {
			var raw json.RawMessage
			if err := rows.Scan(&raw); err != nil {
				rows.Close()
				return nil, nil, "", fmt.Errorf("scan %s: %w", tbl.name, err)
			}
			list = append(list, raw)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, nil, "", fmt.Errorf("rows %s: %w", tbl.name, err)
		}
		rows.Close()

		snap.Tables[tbl.name] = list
		snap.Counts[tbl.name] = len(list)
	}

	gzBytes, shaHex, err := CompressSnapshot(snap)
	if err != nil {
		return nil, nil, "", err
	}
	return snap, gzBytes, shaHex, nil
}

// CompressSnapshot marshals and gzips a snapshot payload, returning the compressed bytes and SHA-256 hex digest.
func CompressSnapshot(snap *SnapshotPayload) ([]byte, string, error) {
	raw, err := json.Marshal(snap)
	if err != nil {
		return nil, "", fmt.Errorf("marshal snapshot: %w", err)
	}
	var buf bytes.Buffer
	gw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, "", fmt.Errorf("init gzip writer: %w", err)
	}
	if _, err := gw.Write(raw); err != nil {
		_ = gw.Close()
		return nil, "", fmt.Errorf("gzip write: %w", err)
	}
	if err := gw.Close(); err != nil {
		return nil, "", fmt.Errorf("gzip close: %w", err)
	}
	compressed := buf.Bytes()
	sum := sha256.Sum256(compressed)
	return compressed, hex.EncodeToString(sum[:]), nil
}

// UploadSnapshot uploads compressed backup bytes to the configured R2 Worker sink.
func (s *Service) UploadSnapshot(ctx context.Context, filename string, gzBytes []byte, shaHex string) (string, error) {
	baseURL := s.workerURL()
	tok := s.token()
	if baseURL == "" || tok == "" {
		return "", fmt.Errorf("nightly R2 backup is not configured (missing BACKUP_WORKER_URL or BACKUP_INGEST_TOKEN)")
	}

	uploadURL := fmt.Sprintf("%s/backups/%s", baseURL, filename)
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, uploadURL, bytes.NewReader(gzBytes))
	if err != nil {
		return "", fmt.Errorf("build upload request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/gzip")
	req.Header.Set("X-Backup-SHA256", shaHex)

	resp, err := s.httpClient().Do(req)
	if err != nil {
		return "", fmt.Errorf("upload backup request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("backup sink returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return strings.TrimSpace(string(body)), nil
}

// ListRemoteBackups fetches the list of stored R2 backup objects from the sink Worker.
func (s *Service) ListRemoteBackups(ctx context.Context) (json.RawMessage, error) {
	baseURL := s.workerURL()
	tok := s.token()
	if baseURL == "" || tok == "" {
		return nil, fmt.Errorf("nightly R2 backup is not configured (missing BACKUP_WORKER_URL or BACKUP_INGEST_TOKEN)")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/backups", nil)
	if err != nil {
		return nil, fmt.Errorf("build list request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+tok)

	resp, err := s.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("list backups request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("read list backups response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("backup sink returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return json.RawMessage(body), nil
}

// RunNightly executes a full export, gzip compression, upload to R2, and writes a non-sensitive audit entry.
func (s *Service) RunNightly(ctx context.Context, now time.Time, triggeredBy string) (*RunResult, error) {
	snap, gzBytes, shaHex, err := s.BuildSnapshot(ctx, now)
	if err != nil {
		return nil, err
	}
	rawJSON, _ := json.Marshal(snap)
	filename := snap.BaghdadDate + ".json.gz"
	key := "backups/" + filename

	workerResp, err := s.UploadSnapshot(ctx, filename, gzBytes, shaHex)
	if err != nil {
		return nil, err
	}

	result := &RunResult{
		OK:                true,
		Key:               key,
		Filename:          filename,
		BaghdadDate:       snap.BaghdadDate,
		SchemaVersion:     snap.SchemaVersion,
		UncompressedBytes: len(rawJSON),
		CompressedBytes:   len(gzBytes),
		SHA256:            shaHex,
		Counts:            snap.Counts,
		WorkerResponse:    workerResp,
	}

	if s.Pool != nil {
		details, _ := json.Marshal(map[string]any{
			"key":                key,
			"baghdad_date":       snap.BaghdadDate,
			"schema_version":     snap.SchemaVersion,
			"uncompressed_bytes": len(rawJSON),
			"compressed_bytes":   len(gzBytes),
			"sha256":             shaHex,
			"counts":             snap.Counts,
			"triggered_by":       triggeredBy,
		})
		_, _ = s.Pool.Exec(ctx,
			`INSERT INTO audit_logs (user_id, user_email, user_name, store_name, action, entity, entity_id, details, ip_address)
			 VALUES (NULL, 'system@venus.internal', 'Nightly Backup', 'VENUS POS', 'NIGHTLY_R2_BACKUP', 'r2_backup', $1, $2::jsonb, 'internal')`,
			key, string(details),
		)
	}

	return result, nil
}
