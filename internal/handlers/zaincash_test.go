package handlers

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"venus_backend/internal/middleware"
)

func newTestZainApp(jwtSecret string) *fiber.App {
	app := fiber.New()
	zainH := &ZainCashHandler{JWTSecret: jwtSecret}

	api := app.Group("/api")
	api.Post("/payments/zaincash/init", zainH.InitZainCash)
	api.Post("/payments/zaincash/confirm", zainH.ConfirmInAppZainCash)
	api.Get("/payments/zaincash/inquiry/:transactionId", zainH.InquiryZainCash)
	api.Get("/zaincash/checkout", zainH.CheckoutZainCash)
	api.Post("/zaincash/checkout/confirm", zainH.ConfirmCheckoutZainCash)
	api.Get("/zaincash/redirect", zainH.RedirectZainCash)
	api.Post("/zaincash/webhook", zainH.WebhookZainCash)

	auth := api.Group("", middleware.JWT(jwtSecret))
	auth.Get("/protected-test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})
	return app
}

func TestZainCashSimulatorLockedByDefault(t *testing.T) {
	t.Setenv("ALLOW_ZAINCASH_SIMULATOR", "false")
	app := newTestZainApp("test-secret-12345678901234567890")

	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/zaincash/checkout?tx=test-uuid-123&order=venus1001&amount=25000", ""},
		{http.MethodPost, "/api/zaincash/checkout/confirm", "tx=abc&order=ord1&amount=25000"},
		{http.MethodPost, "/api/payments/zaincash/confirm", `{"amount":25000,"purpose":"wallet_topup"}`},
	} {
		req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
		if tc.method == http.MethodPost {
			if strings.HasPrefix(tc.body, "{") {
				req.Header.Set("Content-Type", "application/json")
			} else {
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			}
		}
		resp, err := app.Test(req, 2000)
		if err != nil {
			t.Fatalf("%s %s error: %v", tc.method, tc.path, err)
		}
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("%s %s expected 403 when simulator disabled, got %d: %s", tc.method, tc.path, resp.StatusCode, string(body))
		}
		if !strings.Contains(string(body), "simulator_disabled") {
			t.Errorf("%s %s missing simulator_disabled code: %s", tc.method, tc.path, string(body))
		}
	}

	// Unverified webhook must fail with 401 when simulator is disabled
	reqWH := httptest.NewRequest(http.MethodPost, "/api/zaincash/webhook?status=SUCCESS&transaction_id=fake", nil)
	respWH, err := app.Test(reqWH, 2000)
	if err != nil {
		t.Fatalf("webhook error: %v", err)
	}
	if respWH.StatusCode != http.StatusUnauthorized {
		body, _ := io.ReadAll(respWH.Body)
		t.Fatalf("expected 401 on unverified webhook when simulator disabled, got %d: %s", respWH.StatusCode, string(body))
	}

	// Redirect failed page stays 200 OK HTML (no crediting)
	reqRedirect := httptest.NewRequest(http.MethodGet, "/api/zaincash/redirect?status=failed", nil)
	respRedirect, err := app.Test(reqRedirect, 2000)
	if err != nil {
		t.Fatalf("redirect error: %v", err)
	}
	if respRedirect.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(respRedirect.Body)
		t.Fatalf("expected 200 HTML for failed redirect, got %d: %s", respRedirect.StatusCode, string(body))
	}

	// Protected route still returns 401
	reqProt := httptest.NewRequest(http.MethodGet, "/api/protected-test", nil)
	respProt, err := app.Test(reqProt, 2000)
	if err != nil {
		t.Fatalf("protected route error: %v", err)
	}
	if respProt.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 on protected route, got %d", respProt.StatusCode)
	}
}

func TestZainCashSimulatorWhenExplicitlyEnabled(t *testing.T) {
	t.Setenv("ALLOW_ZAINCASH_SIMULATOR", "true")
	app := newTestZainApp("test-secret-12345678901234567890")

	// 1. Checkout renders 200 without hardcoded credentials
	req := httptest.NewRequest(http.MethodGet, "/api/zaincash/checkout?tx=test-uuid-123&order=venus1001&amount=25000", nil)
	resp, err := app.Test(req, 2000)
	if err != nil {
		t.Fatalf("app.Test error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected HTTP 200, got %d: %s", resp.StatusCode, string(body))
	}
	body, _ := io.ReadAll(resp.Body)
	bodyStr := string(body)
	if strings.Contains(bodyStr, `value="9647802999569"`) || strings.Contains(bodyStr, `value="111111"`) || strings.Contains(bodyStr, `value="1111"`) {
		t.Errorf("checkout HTML must not prefill hardcoded test credentials")
	}

	// 2. Init with amount 0 returns 400 (passes auth)
	reqInit := httptest.NewRequest(http.MethodPost, "/api/payments/zaincash/init", bytes.NewBufferString(`{"amount":0}`))
	reqInit.Header.Set("Content-Type", "application/json")
	respInit, err := app.Test(reqInit, 2000)
	if err != nil {
		t.Fatalf("init error: %v", err)
	}
	if respInit.StatusCode != http.StatusBadRequest {
		b, _ := io.ReadAll(respInit.Body)
		t.Fatalf("expected 400 for amount 0, got %d: %s", respInit.StatusCode, string(b))
	}

	// 3. XSS escaping check
	reqXSS := httptest.NewRequest(http.MethodGet, "/api/zaincash/checkout?tx=%3Cscript%3Ealert(1)%3C/script%3E&order=ord%22%3E&amount=25000", nil)
	respXSS, err := app.Test(reqXSS, 2000)
	if err != nil {
		t.Fatalf("app.Test XSS error: %v", err)
	}
	xssBody, _ := io.ReadAll(respXSS.Body)
	if strings.Contains(string(xssBody), "<script>alert(1)</script>") {
		t.Fatalf("XSS vulnerability: unescaped <script> tag reflected in checkout HTML!")
	}

	// 4. ConfirmInAppZainCash rejects negative amount with HTTP 400
	reqConfirmBad := httptest.NewRequest(http.MethodPost, "/api/payments/zaincash/confirm", bytes.NewBufferString(`{"amount":-5000,"purpose":"wallet_topup"}`))
	reqConfirmBad.Header.Set("Content-Type", "application/json")
	respConfirmBad, err := app.Test(reqConfirmBad, 2000)
	if err != nil {
		t.Fatalf("confirm error: %v", err)
	}
	if respConfirmBad.StatusCode != http.StatusBadRequest {
		b, _ := io.ReadAll(respConfirmBad.Body)
		t.Fatalf("expected 400 for negative amount, got %d: %s", respConfirmBad.StatusCode, string(b))
	}
}
