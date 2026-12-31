package backups

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const advisoryLockKey int64 = 88442026

// OperationalTables enumerates every canonical v2-clean table captured in the nightly R2 snapshot.
// Sensitive credentials (`password_hash`) are excluded via explicit column lists,
// and voucher PINs stay strictly AES-256-GCM encrypted (`pin_encrypted`).
var operationalTables = []struct {
	name  string
	query string
}{
	{
		name: "users",
		query: `SELECT id, full_name, shop_name, phone, email, role, wallet_balance, plan_key,
		               subscription_expires_at, device_id, device_locked, is_active,
		               created_at, updated_at, deleted_at
		        FROM users ORDER BY id ASC`,
	},
	{name: "debts", query: `SELECT * FROM debts ORDER BY id ASC`},
	{name: "debt_payments", query: `SELECT * FROM debt_payments ORDER BY id ASC`},
	{name: "subscriptions", query: `SELECT * FROM subscriptions ORDER BY id ASC`},
	{name: "activation_codes", query: `SELECT * FROM activation_codes ORDER BY id ASC`},
	{name: "wallet_transactions", query: `SELECT * FROM wallet_transactions ORDER BY id ASC`},
	{name: "digital_cards", query: `SELECT * FROM digital_cards ORDER BY id ASC`},
	{
		name: "vouchers",
		query: `SELECT id, client_id, card_id, serial_number, pin_encrypted, cost_amount, sell_amount,
		               status, sold_to_id, sold_at, created_at, updated_at, deleted_at
		        FROM vouchers ORDER BY id ASC`,
	},
	{name: "sim_inventory", query: `SELECT * FROM sim_inventory ORDER BY id ASC`},
	{name: "sim_sales", query: `SELECT * FROM sim_sales ORDER BY id ASC`},
	{name: "credit_sales", query: `SELECT * FROM credit_sales ORDER BY id ASC`},
	{name: "expenses", query: `SELECT * FROM expenses ORDER BY id ASC`},
	{name: "tickets", query: `SELECT * FROM tickets ORDER BY id ASC`},
	{name: "announcements", query: `SELECT * FROM announcements ORDER BY id ASC`},
	{name: "zaincash_orders", query: `SELECT * FROM zaincash_orders ORDER BY id ASC`},
	{name: "platform_config", query: `SELECT * FROM platform_config ORDER BY key ASC`},
}

// SnapshotPayload is the uncompressed JSON envelope saved inside each .json.gz backup.
type SnapshotPayload struct {
	ExportedAt  string                       `json:"exported_at"`
	BaghdadDate string                       `json:"baghdad_date"`
	Schema      string                       `json:"schema"`
	Counts      map[string]int               `json:"counts"`
	Tables      map[string][]json.RawMessage `json:"tables"`
}

// RunResult summarizes a completed nightly backup upload.
type RunResult struct {
	OK                bool           `json:"ok"`
	Key               string         `json:"key"`
	Filename          string         `json:"filename"`
	BaghdadDate       string         `json:"baghdad_date"`
	UncompressedBytes int            `json:"uncompressed_bytes"`
	CompressedBytes   int            `json:"compressed_bytes"`
	SHA256            string         `json:"sha256"`
	Counts            map[string]int `json:"counts"`
	WorkerResponse    string         `json:"worker_response,omitempty"`
}

// Service generates full gzipped JSON snapshots and uploads them to the private
// Cloudflare R2 backup sink Worker (`venus-backup-sink`, 30-day retention).
type Service struct {
	Pool       *pgxpool.Pool
	HTTPClient *http.Client
	WorkerURL  string
	Token      string
}

func NewService(pool *pgxpool.Pool, workerURL, token string) *Service {
	return &Service{
		Pool:       pool,
		HTTPClient: &http.Client{Timeout: 90 * time.Second},
		WorkerURL:  strings.TrimRight(strings.TrimSpace(workerURL), "/"),
		Token:      strings.TrimSpace(token),
	}
}

func baghdadLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Baghdad")
	if err != nil {
		return time.FixedZone("UTC+3", 3*3600)
	}
	return loc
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

// IsConfigured reports whether the private R2 backup Worker URL and token are set.
func (s *Service) IsConfigured() bool {
	return s != nil && s.workerURL() != "" && s.token() != ""
}

// BuildSnapshot exports all canonical tables into a gzipped JSON payload with SHA-256 checksum.
func (s *Service) BuildSnapshot(ctx context.Context, now time.Time) (*SnapshotPayload, []byte, string, error) {
	if s == nil || s.Pool == nil {
		return nil, nil, "", fmt.Errorf("database pool is nil")
	}

	baghdadNow := now.In(baghdadLocation())
	snap := &SnapshotPayload{
		ExportedAt:  now.UTC().Format(time.RFC3339),
		BaghdadDate: baghdadNow.Format("2006-01-02"),
		Schema:      "v2-clean",
		Counts:      make(map[string]int, len(operationalTables)),
		Tables:      make(map[string][]json.RawMessage, len(operationalTables)),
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

// CompressSnapshot marshals and gzips a snapshot payload and returns bytes + SHA-256 hex.
func CompressSnapshot(snap *SnapshotPayload) ([]byte, string, error) {
	raw, err := json.Marshal(snap)
	if err != nil {
		return nil, "", fmt.Errorf("marshal snapshot: %w", err)
	}
	var buf bytes.Buffer
	gw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, "", fmt.Errorf("gzip writer: %w", err)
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

// UploadSnapshot PUTs compressed backup bytes to the configured R2 Worker sink.
func (s *Service) UploadSnapshot(ctx context.Context, filename string, gzBytes []byte, shaHex string) (string, error) {
	baseURL := s.workerURL()
	tok := s.token()
	if baseURL == "" || tok == "" {
		return "", fmt.Errorf("خدمة النسخ الاحتياطي R2 غير مهيأة (يرجى ضبط BACKUP_WORKER_URL و BACKUP_INGEST_TOKEN)")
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
		return nil, fmt.Errorf("خدمة النسخ الاحتياطي R2 غير مهيأة")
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

// RunNightly acquires a PostgreSQL advisory lock, exports all canonical tables,
// gzips them, and uploads the snapshot to the private R2 backup Worker.
func (s *Service) RunNightly(ctx context.Context, now time.Time) (*RunResult, error) {
	var locked bool
	if s.Pool != nil {
		if err := s.Pool.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, advisoryLockKey).Scan(&locked); err != nil {
			return nil, fmt.Errorf("advisory lock error: %w", err)
		}
		if !locked {
			return nil, fmt.Errorf("عملية نسخ احتياطي أخرى قيد التنفيذ حالياً")
		}
		defer func() {
			_, _ = s.Pool.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, advisoryLockKey)
		}()
	}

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

	return &RunResult{
		OK:                true,
		Key:               key,
		Filename:          filename,
		BaghdadDate:       snap.BaghdadDate,
		UncompressedBytes: len(rawJSON),
		CompressedBytes:   len(gzBytes),
		SHA256:            shaHex,
		Counts:            snap.Counts,
		WorkerResponse:    workerResp,
	}, nil
}

// StartScheduler runs a daily backup at 03:00 Asia/Baghdad until ctx is canceled.
func (s *Service) StartScheduler(ctx context.Context) {
	if !s.IsConfigured() {
		log.Println("nightly R2 backup scheduler skipped (not configured)")
		return
	}
	go func() {
		loc := baghdadLocation()
		for {
			now := time.Now().In(loc)
			next := time.Date(now.Year(), now.Month(), now.Day(), 3, 0, 0, 0, loc)
			if !next.After(now) {
				next = next.Add(24 * time.Hour)
			}
			timer := time.NewTimer(time.Until(next))
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
				runCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
				res, err := s.RunNightly(runCtx, time.Now())
				cancel()
				if err != nil {
					log.Printf("nightly R2 backup failed: %v", err)
				} else {
					log.Printf("nightly R2 backup ok: key=%s bytes=%d sha256=%s", res.Key, res.CompressedBytes, res.SHA256[:12])
				}
			}
		}
	}()
}
