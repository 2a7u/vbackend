package backup_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"venus_backend/internal/backup"
)

func TestCompressAndUploadSnapshot(t *testing.T) {
	snap := &backup.SnapshotPayload{
		ExportedAt:    "2026-12-31T00:00:00Z",
		BaghdadDate:   "2026-12-31",
		SchemaVersion: 17,
		Counts:        map[string]int{"debt_contracts": 1},
		Tables: map[string][]json.RawMessage{
			"debt_contracts": {json.RawMessage(`{"id":1,"debtor_name":"Ali","total_amount":50000}`)},
		},
	}

	gzBytes, shaHex, err := backup.CompressSnapshot(snap)
	if err != nil {
		t.Fatalf("CompressSnapshot: %v", err)
	}
	if len(gzBytes) == 0 || len(shaHex) != 64 {
		t.Fatalf("unexpected compressed size=%d or sha256=%q", len(gzBytes), shaHex)
	}

	// Verify gzip payload decompresses cleanly to valid JSON.
	gr, err := gzip.NewReader(bytes.NewReader(gzBytes))
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	plain, err := io.ReadAll(gr)
	_ = gr.Close()
	if err != nil {
		t.Fatalf("read decompressed: %v", err)
	}
	var decoded backup.SnapshotPayload
	if err := json.Unmarshal(plain, &decoded); err != nil {
		t.Fatalf("unmarshal snapshot: %v", err)
	}
	if decoded.SchemaVersion != 17 || decoded.Counts["debt_contracts"] != 1 {
		t.Fatalf("unexpected decoded snapshot: %+v", decoded)
	}

	var gotAuth, gotSHA, gotPath string
	var gotLen int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotSHA = r.Header.Get("X-Backup-SHA256")
		gotPath = r.URL.Path
		b, _ := io.ReadAll(r.Body)
		gotLen = len(b)
		if gotAuth != "Bearer test-secret-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true,"key":"backups/2026-12-31.json.gz"}`))
	}))
	defer srv.Close()

	svc := &backup.Service{
		HTTPClient: srv.Client(),
		WorkerURL:  srv.URL,
		Token:      "test-secret-token",
	}
	resp, err := svc.UploadSnapshot(context.Background(), "2026-12-31.json.gz", gzBytes, shaHex)
	if err != nil {
		t.Fatalf("UploadSnapshot: %v", err)
	}
	if gotPath != "/backups/2026-12-31.json.gz" || gotSHA != shaHex || gotLen != len(gzBytes) {
		t.Fatalf("unexpected upload headers/path: path=%q sha=%q len=%d", gotPath, gotSHA, gotLen)
	}
	if !strings.Contains(resp, `"ok":true`) {
		t.Fatalf("unexpected worker response: %s", resp)
	}

	// Verify unauthorized rejection fails cleanly.
	badSvc := &backup.Service{
		HTTPClient: srv.Client(),
		WorkerURL:  srv.URL,
		Token:      "wrong-token",
	}
	if _, err := badSvc.UploadSnapshot(context.Background(), "2026-12-31.json.gz", gzBytes, shaHex); err == nil {
		t.Fatal("expected error when backup sink rejects unauthorized token")
	}
}
