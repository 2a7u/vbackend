package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestConsoleDomainIsolation(t *testing.T) {
	// Create a dummy dist directory for override test
	tmpDir, err := os.MkdirTemp("", "console_dist_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	dummyHTML := "<html><head><title>Admin Console</title></head><body><h1>Console</h1></body></html>"
	if err := os.WriteFile(filepath.Join(tmpDir, "index.html"), []byte(dummyHTML), 0644); err != nil {
		t.Fatalf("failed to write dummy index.html: %v", err)
	}

	// Create a temporary fake APK file
	apkBytes := []byte("fake-venus-pos-android-apk-binary-payload-v1.1.0")
	apkHash := sha256.Sum256(apkBytes)
	expectedSHA := hex.EncodeToString(apkHash[:])
	tmpAPK := filepath.Join(tmpDir, "venus-pos.apk")
	if err := os.WriteFile(tmpAPK, apkBytes, 0644); err != nil {
		t.Fatalf("failed to write temp apk: %v", err)
	}
	t.Setenv("APK_FILE_PATH", tmpAPK)
	t.Setenv("APK_DOWNLOAD_URL", "")

	app := fiber.New()
	app.Get("/api/app-release", handleAppRelease)
	registerConsoleRoutes(app, tmpDir)

	// 1. Host = vapi.urukiq.com -> GET / MUST return JSON {"service":"VENUS Core API","status":"online"}
	req1 := httptest.NewRequest(http.MethodGet, "http://vapi.urukiq.com/", nil)
	resp1, err := app.Test(req1, 2000)
	if err != nil {
		t.Fatalf("app.Test error: %v", err)
	}
	if resp1.StatusCode != http.StatusOK {
		t.Fatalf("vapi.urukiq.com GET / status expected 200, got %d", resp1.StatusCode)
	}
	body1, _ := io.ReadAll(resp1.Body)
	var map1 map[string]string
	if err := json.Unmarshal(body1, &map1); err != nil {
		t.Fatalf("failed to parse JSON response on vapi /: %v, body=%s", err, string(body1))
	}
	if map1["service"] != "VENUS Core API" || map1["status"] != "online" {
		t.Errorf("unexpected json on vapi /: %v", map1)
	}

	// 2. Host = vapi.urukiq.com -> GET /console, /admin, /download MUST return 404
	for _, p := range []string{"/console", "/console/users", "/admin", "/download", "/download/venus-pos.apk"} {
		req := httptest.NewRequest(http.MethodGet, "http://vapi.urukiq.com"+p, nil)
		resp, err := app.Test(req, 2000)
		if err != nil {
			t.Fatalf("app.Test error for vapi %s: %v", p, err)
		}
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("vapi.urukiq.com GET %s expected 404, got %d", p, resp.StatusCode)
		}
	}

	// 3. Host = v.urukiq.com -> GET / MUST serve Landing Page
	reqLanding := httptest.NewRequest(http.MethodGet, "http://v.urukiq.com/", nil)
	respLanding, err := app.Test(reqLanding, 2000)
	if err != nil {
		t.Fatalf("v.urukiq.com GET / error: %v", err)
	}
	if respLanding.StatusCode != http.StatusOK {
		t.Fatalf("v.urukiq.com GET / expected 200, got %d", respLanding.StatusCode)
	}
	landingBody, _ := io.ReadAll(respLanding.Body)
	if !strings.Contains(string(landingBody), "نظام نقاط البيع والمحافظ الرقمية الأذكى في العراق") &&
		!strings.Contains(string(landingBody), "VENUS POS") {
		t.Errorf("v.urukiq.com GET / did not return expected landing page content")
	}

	// 4. Host = v.urukiq.com -> GET /download MUST serve Download Center
	reqDL := httptest.NewRequest(http.MethodGet, "http://v.urukiq.com/download", nil)
	respDL, err := app.Test(reqDL, 2000)
	if err != nil {
		t.Fatalf("v.urukiq.com GET /download error: %v", err)
	}
	if respDL.StatusCode != http.StatusOK {
		t.Fatalf("v.urukiq.com GET /download expected 200, got %d", respDL.StatusCode)
	}
	dlBody, _ := io.ReadAll(respDL.Body)
	if !strings.Contains(string(dlBody), "تحميل APK للأندرويد") {
		t.Errorf("v.urukiq.com GET /download did not return expected download center HTML")
	}

	// 5. Host = v.urukiq.com -> GET /console MUST return override index.html
	reqConsole := httptest.NewRequest(http.MethodGet, "http://v.urukiq.com/console", nil)
	respConsole, err := app.Test(reqConsole, 2000)
	if err != nil {
		t.Fatalf("v.urukiq.com GET /console error: %v", err)
	}
	if respConsole.StatusCode != http.StatusOK {
		t.Fatalf("v.urukiq.com GET /console expected 200, got %d", respConsole.StatusCode)
	}
	consoleBody, _ := io.ReadAll(respConsole.Body)
	if string(consoleBody) != dummyHTML {
		t.Errorf("v.urukiq.com GET /console expected dummy html, got %s", string(consoleBody))
	}

	// 6. Host = v.urukiq.com -> GET /admin/users (SPA fallback) MUST return override index.html
	reqAdmin := httptest.NewRequest(http.MethodGet, "http://v.urukiq.com/admin/users", nil)
	respAdmin, err := app.Test(reqAdmin, 2000)
	if err != nil {
		t.Fatalf("v.urukiq.com GET /admin/users error: %v", err)
	}
	if respAdmin.StatusCode != http.StatusOK {
		t.Fatalf("v.urukiq.com GET /admin/users expected 200, got %d", respAdmin.StatusCode)
	}
	adminBody, _ := io.ReadAll(respAdmin.Body)
	if string(adminBody) != dummyHTML {
		t.Errorf("v.urukiq.com GET /admin/users expected dummy html, got %s", string(adminBody))
	}

	// 7. Embedded Console Fallback on v.urukiq.com/console
	appEmbedded := fiber.New()
	appEmbedded.Get("/api/app-release", handleAppRelease)
	registerConsoleRoutes(appEmbedded, "/nonexistent_dir")
	reqEmb := httptest.NewRequest(http.MethodGet, "http://v.urukiq.com/console", nil)
	respEmb, err := appEmbedded.Test(reqEmb, 2000)
	if err != nil {
		t.Fatalf("appEmbedded GET /console error: %v", err)
	}
	if respEmb.StatusCode != http.StatusOK {
		t.Fatalf("v.urukiq.com embedded GET /console expected 200, got %d", respEmb.StatusCode)
	}
	embBody, _ := io.ReadAll(respEmb.Body)
	if !strings.Contains(string(embBody), "فينوس") || !strings.Contains(string(embBody), "لوحة التحكم") {
		t.Errorf("expected embedded console html containing فينوس and لوحة التحكم")
	}

	// 8. Legacy 301 Redirects from console.urukiq.com -> https://v.urukiq.com
	cases := []struct {
		in   string
		want string
	}{
		{"/", "https://v.urukiq.com/console"},
		{"/users?tab=wallet", "https://v.urukiq.com/console/users?tab=wallet"},
		{"/download", "https://v.urukiq.com/download"},
		{"/console", "https://v.urukiq.com/console"},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, "http://console.urukiq.com"+tc.in, nil)
		resp, err := appEmbedded.Test(req, 2000)
		if err != nil {
			t.Fatalf("console.urukiq.com GET %s error: %v", tc.in, err)
		}
		if resp.StatusCode != http.StatusMovedPermanently {
			t.Errorf("console.urukiq.com GET %s expected 301, got %d", tc.in, resp.StatusCode)
		}
		if loc := resp.Header.Get("Location"); loc != tc.want {
			t.Errorf("console.urukiq.com GET %s Location expected %s, got %s", tc.in, tc.want, loc)
		}
	}

	// 9. Public assets: appicon.png and venus_logo.svg
	reqIcon := httptest.NewRequest(http.MethodGet, "http://v.urukiq.com/assets/appicon.png", nil)
	respIcon, err := appEmbedded.Test(reqIcon, 2000)
	if err != nil {
		t.Fatalf("GET /assets/appicon.png error: %v", err)
	}
	if respIcon.StatusCode != http.StatusOK || !strings.Contains(respIcon.Header.Get("Content-Type"), "image/png") {
		t.Errorf("GET /assets/appicon.png unexpected status/type: %d %s", respIcon.StatusCode, respIcon.Header.Get("Content-Type"))
	}

	reqSVG := httptest.NewRequest(http.MethodGet, "http://v.urukiq.com/assets/venus_logo.svg", nil)
	respSVG, err := appEmbedded.Test(reqSVG, 2000)
	if err != nil {
		t.Fatalf("GET /assets/venus_logo.svg error: %v", err)
	}
	if respSVG.StatusCode != http.StatusOK || !strings.Contains(respSVG.Header.Get("Content-Type"), "image/svg+xml") {
		t.Errorf("GET /assets/venus_logo.svg unexpected status/type: %d %s", respSVG.StatusCode, respSVG.Header.Get("Content-Type"))
	}

	// 10. Release metadata & live APK download headers + SHA-256
	reqRel := httptest.NewRequest(http.MethodGet, "http://v.urukiq.com/api/app-release", nil)
	respRel, err := appEmbedded.Test(reqRel, 2000)
	if err != nil {
		t.Fatalf("GET /api/app-release error: %v", err)
	}
	if respRel.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/app-release expected 200, got %d", respRel.StatusCode)
	}
	var rel appReleaseInfo
	relBytes, _ := io.ReadAll(respRel.Body)
	if err := json.Unmarshal(relBytes, &rel); err != nil {
		t.Fatalf("decode /api/app-release error: %v", err)
	}
	if !rel.ApkAvailable || rel.SHA256 != expectedSHA || rel.FileSizeBytes != int64(len(apkBytes)) {
		t.Errorf("unexpected release info: %+v (expected sha %s)", rel, expectedSHA)
	}

	reqAPK := httptest.NewRequest(http.MethodGet, "http://v.urukiq.com/download/venus-pos.apk", nil)
	respAPK, err := appEmbedded.Test(reqAPK, 2000)
	if err != nil {
		t.Fatalf("GET /download/venus-pos.apk error: %v", err)
	}
	if respAPK.StatusCode != http.StatusOK {
		t.Fatalf("GET /download/venus-pos.apk expected 200, got %d", respAPK.StatusCode)
	}
	if ct := respAPK.Header.Get("Content-Type"); ct != "application/vnd.android.package-archive" {
		t.Errorf("APK Content-Type expected application/vnd.android.package-archive, got %s", ct)
	}
	if cd := respAPK.Header.Get("Content-Disposition"); !strings.Contains(cd, "venus-pos.apk") {
		t.Errorf("APK Content-Disposition expected filename venus-pos.apk, got %s", cd)
	}
	gotAPK, _ := io.ReadAll(respAPK.Body)
	if string(gotAPK) != string(apkBytes) {
		t.Errorf("APK body mismatch")
	}

	// 11. Localhost fallback: GET http://localhost/console MUST return 200 OK
	reqLocal := httptest.NewRequest(http.MethodGet, "http://localhost/console", nil)
	respLocal, err := appEmbedded.Test(reqLocal, 2000)
	if err != nil {
		t.Fatalf("localhost /console error: %v", err)
	}
	if respLocal.StatusCode != http.StatusOK {
		t.Fatalf("localhost GET /console expected 200, got %d", respLocal.StatusCode)
	}

	// 12. Unknown portal path MUST return 404 (no wildcard swallowing)
	req404 := httptest.NewRequest(http.MethodGet, "http://v.urukiq.com/does-not-exist", nil)
	resp404, err := appEmbedded.Test(req404, 2000)
	if err != nil {
		t.Fatalf("GET /does-not-exist error: %v", err)
	}
	if resp404.StatusCode != http.StatusNotFound {
		t.Errorf("v.urukiq.com GET /does-not-exist expected 404, got %d", resp404.StatusCode)
	}

	// 13. Favicon SVG endpoint + zero FontAwesome CDN + pure Arabic UI assertions
	reqFav := httptest.NewRequest(http.MethodGet, "http://v.urukiq.com/favicon.svg", nil)
	respFav, err := appEmbedded.Test(reqFav, 2000)
	if err != nil {
		t.Fatalf("GET /favicon.svg error: %v", err)
	}
	if respFav.StatusCode != http.StatusOK || !strings.Contains(respFav.Header.Get("Content-Type"), "image/svg+xml") {
		t.Errorf("GET /favicon.svg unexpected status/type: %d %s", respFav.StatusCode, respFav.Header.Get("Content-Type"))
	}
	for _, forbidden := range []string{"font-awesome", "Feature Flags", "Force Update", "Factory Reset", "Kill-Switch", "SuperAdmin"} {
		if strings.Contains(string(embBody), forbidden) {
			t.Errorf("console.html must not contain legacy string %q", forbidden)
		}
	}
	if !strings.Contains(string(embBody), `dir="ltr"`) || !strings.Contains(string(embBody), `id="users-mobile-cards"`) {
		t.Errorf("console.html missing dir=ltr or mobile stacked cards container")
	}
}
