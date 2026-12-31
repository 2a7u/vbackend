package server

import (
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"

	"github.com/gofiber/fiber/v2"

	"venus_backend/web"
)

func requestHost(c *fiber.Ctx) string {
	host := strings.ToLower(strings.TrimSpace(c.Hostname()))
	if idx := strings.IndexByte(host, ':'); idx >= 0 {
		host = host[:idx]
	}
	return host
}

func isLegacyConsoleHost(c *fiber.Ctx) bool {
	return requestHost(c) == "console.urukiq.com"
}

func isAPIOnlyHost(c *fiber.Ctx) bool {
	return requestHost(c) == "vapi.urukiq.com"
}

func legacyRedirectURL(c *fiber.Ctx) string {
	uri := string(c.Request().RequestURI())
	if !strings.HasPrefix(uri, "/") {
		uri = "/" + uri
	}
	return "https://v.urukiq.com" + uri
}

func serveDistIndex(c *fiber.Ctx, distFS fs.FS) error {
	raw, err := fs.ReadFile(distFS, "index.html")
	if err != nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Web portal build missing")
	}
	c.Set(fiber.HeaderContentType, "text/html; charset=utf-8")
	c.Set("Cache-Control", "no-store, no-cache, must-revalidate")
	c.Set("Pragma", "no-cache")
	c.Set("X-Content-Type-Options", "nosniff")
	return c.Send(raw)
}

func tryServeDistAsset(c *fiber.Ctx, distFS fs.FS, cleanPath string) bool {
	if cleanPath == "" || cleanPath == "." {
		return false
	}
	data, err := fs.ReadFile(distFS, cleanPath)
	if err != nil {
		return false
	}
	ext := strings.ToLower(path.Ext(cleanPath))
	ct := mime.TypeByExtension(ext)
	switch ext {
	case ".woff2":
		ct = "font/woff2"
	case ".svg":
		ct = "image/svg+xml; charset=utf-8"
	case ".js", ".mjs":
		ct = "application/javascript; charset=utf-8"
	case ".css":
		ct = "text/css; charset=utf-8"
	}
	if ct == "" {
		ct = http.DetectContentType(data)
	}
	c.Set(fiber.HeaderContentType, ct)
	c.Set("Cache-Control", "public, max-age=31536000, immutable")
	c.Set("X-Content-Type-Options", "nosniff")
	_ = c.Send(data)
	return true
}

// registerPortalRoutes mounts the embedded Vite+React portal with strict host isolation:
//   - console.urukiq.com -> 301 redirect to https://v.urukiq.com
//   - vapi.urukiq.com    -> API-only (404 on /console & /download)
//   - v.urukiq.com / local -> embedded dist SPA (/, /download, /console)
func registerPortalRoutes(app *fiber.App) {
	distFS, err := fs.Sub(web.DistFS, "dist")
	if err != nil {
		return
	}

	handleSPA := func(c *fiber.Ctx) error {
		if isLegacyConsoleHost(c) {
			return c.Redirect(legacyRedirectURL(c), fiber.StatusMovedPermanently)
		}
		if isAPIOnlyHost(c) {
			if c.Path() == "/" {
				return c.JSON(fiber.Map{"service": "VENUS Core API v2-clean", "status": "online"})
			}
			return fiber.ErrNotFound
		}
		return serveDistIndex(c, distFS)
	}

	app.Get("/", handleSPA)
	app.Get("/download", handleSPA)
	app.Get("/console", handleSPA)
	app.Get("/console/*", handleSPA)
	app.Get("/admin", handleSPA)
	app.Get("/admin/*", handleSPA)

	app.Get("/*", func(c *fiber.Ctx) error {
		p := c.Path()
		if p == "/api" || strings.HasPrefix(p, "/api/") || p == "/healthz" || p == "/health" {
			return fiber.ErrNotFound
		}
		if isLegacyConsoleHost(c) {
			return c.Redirect(legacyRedirectURL(c), fiber.StatusMovedPermanently)
		}
		if isAPIOnlyHost(c) {
			return fiber.ErrNotFound
		}
		rel := strings.TrimPrefix(path.Clean(p), "/")
		if tryServeDistAsset(c, distFS, rel) {
			return nil
		}
		return fiber.ErrNotFound
	})
}
