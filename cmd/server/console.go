// Domain-isolated portal & admin console hosting for VENUS POS.
//
// Routing rules:
//   - v.urukiq.com (and www.v.urukiq.com / localhost):
//       GET /                      -> Public Landing Page (landing.html)
//       GET /download              -> App Download Center (download.html)
//       GET /download/venus-pos.apk
//       GET /downloads/venus-pos.apk -> Direct Android APK download (or external APK_DOWNLOAD_URL)
//       GET /console, /console/*   -> 7-Tab Native Go Admin Console (console.html)
//       GET /admin, /admin/*       -> 7-Tab Native Go Admin Console (console.html)
//   - console.urukiq.com (or console.*):
//       HTTP 301 redirect to https://v.urukiq.com (preserving path semantics & query string)
//   - vapi.urukiq.com (or any other host):
//       API-only host. GET / returns {"service": "VENUS Core API", "status": "online"}.
//       Portal & console routes return 404 Not Found.
package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

//go:embed console.html
var embeddedConsoleHTML string

//go:embed landing.html
var embeddedLandingHTML string

//go:embed download.html
var embeddedDownloadHTML string

//go:embed appicon.png
var embeddedAppIcon []byte

//go:embed venus_logo.svg
var embeddedVenusLogoSVG []byte

//go:embed favicon.svg
var embeddedFaviconSVG []byte

//go:embed favicon.ico
var embeddedFaviconICO []byte

// consoleShellFiles must never be cached by browsers or proxies.
var consoleShellFiles = map[string]bool{
	"index.html":                true,
	"flutter_service_worker.js": true,
	"flutter_bootstrap.js":      true,
	"version.json":              true,
	"manifest.json":             true,
}

type appReleaseInfo struct {
	Version       string            `json:"version"`
	BuildNumber   string            `json:"build_number"`
	ReleaseDate   string            `json:"release_date"`
	ApkAvailable  bool              `json:"apk_available"`
	DownloadURL   string            `json:"download_url"`
	Downloads     map[string]string `json:"downloads,omitempty"`
	FileSizeBytes int64             `json:"file_size_bytes,omitempty"`
	FileSizeLabel string            `json:"file_size_label,omitempty"`
	SHA256        string            `json:"sha256,omitempty"`
}

type apkCacheEntry struct {
	path    string
	modTime time.Time
	size    int64
	sha256  string
}

var (
	apkCacheMu sync.Mutex
	apkCache   apkCacheEntry
)

func requestHost(c *fiber.Ctx) string {
	host := strings.ToLower(strings.TrimSpace(c.Hostname()))
	if idx := strings.Index(host, ":"); idx != -1 {
		host = host[:idx]
	}
	return host
}

func isLocalHost(c *fiber.Ctx) bool {
	host := requestHost(c)
	return host == "localhost" || host == "127.0.0.1" || strings.HasPrefix(host, "192.168.")
}

func isPortalHost(c *fiber.Ctx) bool {
	host := requestHost(c)
	return host == "v.urukiq.com" || host == "www.v.urukiq.com" || isLocalHost(c)
}

func isLegacyConsoleHost(c *fiber.Ctx) bool {
	host := requestHost(c)
	return host == "console.urukiq.com" || strings.HasPrefix(host, "console.")
}

func legacyRedirectTarget(c *fiber.Ctx) string {
	p := c.Path()
	var targetPath string
	switch {
	case p == "" || p == "/":
		targetPath = "/console"
	case p == "/download" || strings.HasPrefix(p, "/download/") || strings.HasPrefix(p, "/downloads/"):
		targetPath = p
	case p == "/console" || strings.HasPrefix(p, "/console/") || p == "/admin" || strings.HasPrefix(p, "/admin/"):
		targetPath = p
	default:
		if !strings.HasPrefix(p, "/") {
			p = "/" + p
		}
		targetPath = "/console" + p
	}
	target := "https://v.urukiq.com" + targetPath
	if rawQ := string(c.Request().URI().QueryString()); rawQ != "" {
		target += "?" + rawQ
	}
	return target
}

func formatBytes(b int64) string {
	if b <= 0 {
		return ""
	}
	const mb = 1024.0 * 1024.0
	const kb = 1024.0
	if float64(b) >= mb {
		return fmt.Sprintf("%.1f MB", float64(b)/mb)
	}
	if float64(b) >= kb {
		return fmt.Sprintf("%.1f KB", float64(b)/kb)
	}
	return fmt.Sprintf("%d B", b)
}

func getAPKFilePath() string {
	if p := strings.TrimSpace(os.Getenv("APK_FILE_PATH")); p != "" {
		return p
	}
	return "./downloads/venus-pos.apk"
}

func getAppReleaseInfo() appReleaseInfo {
	info := appReleaseInfo{
		Version:      getenv("APP_VERSION", "1.2.1"),
		BuildNumber:  getenv("APP_BUILD_NUMBER", "5"),
		ReleaseDate:  getenv("APP_RELEASE_DATE", "2026-12-31"),
		ApkAvailable: false,
		DownloadURL:  "/download/venus-pos.apk",
	}

	apkPath := getAPKFilePath()
	if st, err := os.Stat(apkPath); err == nil && !st.IsDir() {
		info.ApkAvailable = true
		info.DownloadURL = "/download/venus-pos.apk"
		info.FileSizeBytes = st.Size()
		info.FileSizeLabel = formatBytes(st.Size())

		apkCacheMu.Lock()
		if apkCache.path == apkPath && apkCache.size == st.Size() && apkCache.modTime.Equal(st.ModTime()) && apkCache.sha256 != "" {
			info.SHA256 = apkCache.sha256
			apkCacheMu.Unlock()
			return info
		}
		apkCacheMu.Unlock()

		if f, err := os.Open(apkPath); err == nil {
			h := sha256.New()
			if _, err := io.Copy(h, f); err == nil {
				sum := hex.EncodeToString(h.Sum(nil))
				info.SHA256 = sum
				apkCacheMu.Lock()
				apkCache = apkCacheEntry{
					path:    apkPath,
					modTime: st.ModTime(),
					size:    st.Size(),
					sha256:  sum,
				}
				apkCacheMu.Unlock()
			}
			_ = f.Close()
		}
		return info
	}

	if extURL := strings.TrimSpace(os.Getenv("APK_DOWNLOAD_URL")); extURL != "" {
		info.ApkAvailable = true
		info.DownloadURL = extURL
		downloads := map[string]string{
			"arm64_v8a": extURL,
		}
		if armv7 := strings.TrimSpace(os.Getenv("APK_DOWNLOAD_URL_ARMV7")); armv7 != "" {
			downloads["armeabi_v7a"] = armv7
		}
		if x86 := strings.TrimSpace(os.Getenv("APK_DOWNLOAD_URL_X86_64")); x86 != "" {
			downloads["x86_64"] = x86
		}
		info.Downloads = downloads
		if rawSize := strings.TrimSpace(os.Getenv("APK_FILE_SIZE_BYTES")); rawSize != "" {
			if sz, err := strconv.ParseInt(rawSize, 10, 64); err == nil && sz > 0 {
				info.FileSizeBytes = sz
				info.FileSizeLabel = formatBytes(sz)
			}
		}
		if sha := strings.TrimSpace(os.Getenv("APK_SHA256")); sha != "" {
			info.SHA256 = sha
		}
	}
	return info
}

func handleAppRelease(c *fiber.Ctx) error {
	noCacheHeaders(c)
	return c.JSON(getAppReleaseInfo())
}

// noCacheHeaders sets strict no-cache response headers.
func noCacheHeaders(c *fiber.Ctx) {
	c.Set("Cache-Control", "no-store, no-cache, must-revalidate, proxy-revalidate")
	c.Set("Pragma", "no-cache")
	c.Set("Expires", "0")
}

// serveConsoleIndex sends console.html (or distDir index.html if present) with strict no-cache headers.
func serveConsoleIndex(c *fiber.Ctx, distDir string) error {
	noCacheHeaders(c)
	c.Set(fiber.HeaderContentType, "text/html; charset=utf-8")
	if distDir != "" {
		if data, err := os.ReadFile(filepath.Join(distDir, "index.html")); err == nil && len(data) > 0 {
			return c.SendString(string(data))
		}
	}
	if embeddedConsoleHTML != "" {
		return c.SendString(embeddedConsoleHTML)
	}
	return fiber.ErrNotFound
}

func serveEmbeddedHTML(c *fiber.Ctx, html string) error {
	noCacheHeaders(c)
	c.Set(fiber.HeaderContentType, "text/html; charset=utf-8")
	if html == "" {
		return fiber.ErrNotFound
	}
	return c.SendString(html)
}

// sendConsoleFile serves one static asset from distDir. Returns false when
// the path does not resolve to a regular file (caller decides the fallback).
func sendConsoleFile(c *fiber.Ctx, distDir, rel string) (bool, error) {
	if distDir == "" || strings.Contains(rel, "..") {
		return false, nil
	}
	full := filepath.Join(distDir, filepath.FromSlash(rel))
	st, err := os.Stat(full)
	if err != nil || st.IsDir() {
		return false, nil
	}
	if consoleShellFiles[strings.ToLower(filepath.Base(rel))] {
		noCacheHeaders(c)
	}
	if err := c.SendFile(full); err != nil {
		return false, err
	}
	return true, nil
}

func serveAPKDownload(c *fiber.Ctx) error {
	if isLegacyConsoleHost(c) {
		return c.Redirect(legacyRedirectTarget(c), fiber.StatusMovedPermanently)
	}
	if !isPortalHost(c) {
		return fiber.ErrNotFound
	}

	apkPath := getAPKFilePath()
	if st, err := os.Stat(apkPath); err == nil && !st.IsDir() {
		c.Set(fiber.HeaderContentType, "application/vnd.android.package-archive")
		c.Set(fiber.HeaderContentDisposition, `attachment; filename="venus-pos.apk"`)
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("Cache-Control", "no-cache")
		return c.SendFile(apkPath)
	}

	if extURL := strings.TrimSpace(os.Getenv("APK_DOWNLOAD_URL")); extURL != "" {
		return c.Redirect(extURL, fiber.StatusFound)
	}

	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
		"error":         "ملف التطبيق غير مرفوع حالياً",
		"download_page": "/download",
	})
}

func serveConsoleRoute(c *fiber.Ctx, distDir, prefix string) error {
	if isLegacyConsoleHost(c) {
		return c.Redirect(legacyRedirectTarget(c), fiber.StatusMovedPermanently)
	}
	if !isPortalHost(c) {
		return fiber.ErrNotFound
	}

	rel := strings.TrimPrefix(c.Path(), prefix)
	rel = strings.TrimPrefix(rel, "/")
	if rel != "" && !strings.EqualFold(rel, "index.html") {
		served, err := sendConsoleFile(c, distDir, rel)
		if err != nil {
			return err
		}
		if served {
			return nil
		}
	}
	return serveConsoleIndex(c, distDir)
}

// registerConsoleRoutes sets up domain-isolated routing for v.urukiq.com,
// legacy 301 redirects for console.urukiq.com, and API-only responses for vapi.urukiq.com.
func registerConsoleRoutes(app *fiber.App, distDir string) {
	// Public app icon / SVG logo routes (accessible on all hosts)
	servePNG := func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, "image/png")
		c.Set("Cache-Control", "public, max-age=86400")
		if len(embeddedAppIcon) > 0 {
			return c.Send(embeddedAppIcon)
		}
		return c.SendFile("./public/appicon.png")
	}
	app.Get("/assets/appicon.png", servePNG)
	app.Get("/appicon.png", servePNG)
	app.Get("/favicon.ico", func(c *fiber.Ctx) error {
		if len(embeddedFaviconICO) > 0 {
			c.Set(fiber.HeaderContentType, "image/x-icon")
			c.Set("Cache-Control", "public, max-age=86400")
			return c.Send(embeddedFaviconICO)
		}
		c.Set(fiber.HeaderContentType, "image/png")
		if len(embeddedAppIcon) > 0 {
			return c.Send(embeddedAppIcon)
		}
		return c.SendStatus(fiber.StatusNoContent)
	})
	app.Get("/favicon.svg", func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, "image/svg+xml; charset=utf-8")
		c.Set("Cache-Control", "public, max-age=86400")
		if len(embeddedFaviconSVG) > 0 {
			return c.Send(embeddedFaviconSVG)
		}
		return fiber.ErrNotFound
	})
	app.Get("/assets/venus_logo.svg", func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, "image/svg+xml; charset=utf-8")
		c.Set("Cache-Control", "public, max-age=86400")
		if len(embeddedVenusLogoSVG) > 0 {
			return c.Send(embeddedVenusLogoSVG)
		}
		return fiber.ErrNotFound
	})

	isReserved := func(p string) bool {
		return p == "/api" || strings.HasPrefix(p, "/api/") ||
			p == "/ws" || strings.HasPrefix(p, "/ws/") ||
			p == "/health" || p == "/healthz" || p == "/readyz" ||
			p == "/assets/appicon.png" || p == "/assets/venus_logo.svg" ||
			p == "/appicon.png" || p == "/favicon.ico" || p == "/favicon.svg"
	}

	// 1. Root route: domain check
	app.Get("/", func(c *fiber.Ctx) error {
		if isLegacyConsoleHost(c) {
			return c.Redirect(legacyRedirectTarget(c), fiber.StatusMovedPermanently)
		}
		if isPortalHost(c) {
			return serveEmbeddedHTML(c, embeddedLandingHTML)
		}
		// vapi.urukiq.com or any non-portal host
		return c.JSON(fiber.Map{
			"service": "VENUS Core API",
			"status":  "online",
		})
	})

	// 2. App Download Center & APK endpoints
	app.Get("/download", func(c *fiber.Ctx) error {
		if isLegacyConsoleHost(c) {
			return c.Redirect(legacyRedirectTarget(c), fiber.StatusMovedPermanently)
		}
		if isPortalHost(c) {
			return serveEmbeddedHTML(c, embeddedDownloadHTML)
		}
		return fiber.ErrNotFound
	})
	app.Get("/download/venus-pos.apk", serveAPKDownload)
	app.Get("/downloads/venus-pos.apk", serveAPKDownload)

	// 3. Admin Console routes (/console and /admin)
	app.All("/console", func(c *fiber.Ctx) error {
		return serveConsoleRoute(c, distDir, "/console")
	})
	app.All("/console/*", func(c *fiber.Ctx) error {
		return serveConsoleRoute(c, distDir, "/console")
	})
	app.All("/admin", func(c *fiber.Ctx) error {
		return serveConsoleRoute(c, distDir, "/admin")
	})
	app.All("/admin/*", func(c *fiber.Ctx) error {
		return serveConsoleRoute(c, distDir, "/admin")
	})

	// 4. Fallback route: 301 for legacy console host, static file check on portal host, 404 otherwise
	app.Get("/*", func(c *fiber.Ctx) error {
		p := c.Path()
		if isReserved(p) {
			return fiber.ErrNotFound
		}
		if isLegacyConsoleHost(c) {
			return c.Redirect(legacyRedirectTarget(c), fiber.StatusMovedPermanently)
		}
		if !isPortalHost(c) {
			return fiber.ErrNotFound
		}

		rel := strings.TrimPrefix(p, "/")
		if rel == "" {
			return serveEmbeddedHTML(c, embeddedLandingHTML)
		}
		served, err := sendConsoleFile(c, distDir, rel)
		if err != nil {
			return err
		}
		if !served {
			return fiber.ErrNotFound
		}
		return nil
	})
}
