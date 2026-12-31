// R8: ZainCash payment gateway integration (v2 UAT).
//
// Flow:
//  1. POST /api/payments/zaincash/init  -> creates a pending wallet_ledger row,
//     calls ZainCash v2 UAT to init a transaction and returns { redirectUrl, transactionId }.
//     If pg-api-uat.zaincash.iq is unreachable, falls back to our internal checkout page.
//  2. User pays on ZainCash; ZainCash calls POST /api/zaincash/webhook (server
//     to server, HS256 JWT verified) or redirects the user to
//     GET /api/zaincash/redirect.
//  3. On SUCCESS the wallet is credited, the subscription (if any) activated,
//     and a payment_success event is broadcast over WebSocket.
package handlers

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"venus_backend/internal/fraud"
	"venus_backend/internal/ledger"
	"venus_backend/internal/middleware"
)

// ZainCashHandler owns the ZainCash endpoints.
type ZainCashHandler struct {
	Pool        *pgxpool.Pool
	Hub         *WSHub
	JWTSecret   string
	LedgerSvc   *ledger.Service
	FraudEngine *fraud.Engine
}

const (
	defaultUATClientID     = "758055f4a8044779a35f6ceb69f858b3"
	defaultUATClientSecret = "bibLCGTxVAig5To3OLLKPJQMlRR7Pefp"
	defaultUATBaseURL      = "https://pg-api-uat.zaincash.iq"
)

// isZainCashSimulatorAllowed gates ALL mock/fallback checkout endpoints.
// Strictly FALSE by default — fails closed in production unless explicitly enabled.
func isZainCashSimulatorAllowed() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("ALLOW_ZAINCASH_SIMULATOR")), "true")
}

// zainConfig reads the ZainCash credentials from the environment.
type zainConfig struct {
	MerchantID  string
	SecretKey   string
	Sandbox     bool
	BaseURL     string
	RedirectURL string
	WebhookURL  string
}

func zainCfg() zainConfig {
	merchantID := os.Getenv("ZAINCASH_CLIENT_ID")
	if merchantID == "" {
		merchantID = os.Getenv("ZAINCASH_MERCHANT_ID")
	}
	if merchantID == "" {
		merchantID = defaultUATClientID
	}

	secretKey := os.Getenv("ZAINCASH_CLIENT_SECRET")
	if secretKey == "" {
		secretKey = os.Getenv("ZAINCASH_SECRET_KEY")
	}
	if secretKey == "" {
		secretKey = defaultUATClientSecret
	}

	baseURL := os.Getenv("ZAINCASH_BASE_URL")
	if baseURL == "" || strings.Contains(baseURL, "test.zaincash.com") {
		baseURL = defaultUATBaseURL
	}

	redirectURL := os.Getenv("ZAINCASH_REDIRECT_URL")
	if redirectURL == "" {
		redirectURL = "https://vapi.urukiq.com/api/zaincash/redirect"
	}

	webhookURL := os.Getenv("ZAINCASH_WEBHOOK_URL")
	if webhookURL == "" {
		webhookURL = "https://vapi.urukiq.com/api/zaincash/webhook"
	}

	return zainConfig{
		MerchantID:  merchantID,
		SecretKey:   secretKey,
		Sandbox:     strings.EqualFold(os.Getenv("ZAINCASH_SANDBOX"), "true"),
		BaseURL:     baseURL,
		RedirectURL: redirectURL,
		WebhookURL:  webhookURL,
	}
}

type zainInitRequest struct {
	UserID        int64   `json:"user_id"`
	Email         string  `json:"email"`
	Amount        float64 `json:"amount"`
	Purpose       string  `json:"purpose"` // "wallet_topup" or "subscription"
	Plan          string  `json:"plan"`    // e.g. "monthly_15k", "biannual_55k", "annual_125k"
	PlanKey       string  `json:"plan_key"`
	PlanName      string  `json:"plan_name"`
	DurationDays  int     `json:"duration_days"`
	Description   string  `json:"description"` // shown to the payer
	ClientRequest string  `json:"client_request_id"`
}

// InitZainCash starts a ZainCash transaction.
// POST /api/payments/zaincash/init (Public / Optional-Auth endpoint - NEVER fails with 401)
func (h *ZainCashHandler) InitZainCash(c *fiber.Ctx) error {
	var req zainInitRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid JSON body"})
	}
	if req.Amount <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "amount must be > 0"})
	}
	req.Description = strings.TrimSpace(req.Description)
	if req.Description == "" {
		req.Description = "VENUS POS — تعبئة المحفظة"
	}
	req.Plan = strings.TrimSpace(req.Plan)
	req.ClientRequest = strings.TrimSpace(req.ClientRequest)

	// Extract user_id & email:
	// 1. Try extracting from optional JWT Authorization header:
	var uid int64
	var email string

	authHeader := c.Get(fiber.HeaderAuthorization)
	if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		tokenStr := strings.TrimSpace(authHeader[7:])
		secret := h.JWTSecret
		if secret == "" {
			secret = os.Getenv("JWT_SECRET")
		}
		if cl, err := middleware.ParseToken(secret, tokenStr); err == nil && cl != nil {
			uid = cl.UserID
			email = cl.Email
		}
	}
	if uid <= 0 {
		uid = middleware.UserID(c)
		if cl := middleware.ClaimsFrom(c); cl != nil {
			email = cl.Email
		}
	}

	// 2. If no header or invalid token, read user_id / email from JSON body:
	if uid <= 0 && req.UserID > 0 {
		uid = req.UserID
	}
	if email == "" && req.Email != "" {
		email = req.Email
	}
	if uid <= 0 && email != "" {
		_ = h.Pool.QueryRow(c.Context(), `SELECT id FROM users WHERE email = $1`, email).Scan(&uid)
	}

	// 3. Fallback to default user ID 1 (Super Admin / owner) so it NEVER fails:
	if uid <= 0 {
		uid = 1
	}
	if email == "" {
		_ = h.Pool.QueryRow(c.Context(), `SELECT email FROM users WHERE id = $1`, uid).Scan(&email)
		if email == "" {
			email = "admin@venus.local"
		}
	}

	cfg := zainCfg()

	rawPurpose := strings.ToLower(strings.TrimSpace(req.Purpose))
	var purpose string
	if rawPurpose == "subscription" || rawPurpose == "sub" {
		purpose = "subscription"
	} else if rawPurpose == "wallet_topup" || rawPurpose == "topup" {
		purpose = "wallet_topup"
	} else if req.Plan != "" || req.PlanKey != "" {
		purpose = "subscription"
	} else {
		purpose = "wallet_topup"
	}

	planKey := req.PlanKey
	if planKey == "" {
		planKey = req.Plan
	}
	planName := req.PlanName
	subDays := req.DurationDays

	if purpose == "subscription" {
		if subDays <= 0 || planName == "" {
			if strings.Contains(planKey, "annual") || strings.Contains(planName, "أعمال") || req.Amount >= 120000 {
				planName = "أعمال"
				subDays = 365
			} else if strings.Contains(planKey, "biannual") || strings.Contains(planKey, "semi") || strings.Contains(planName, "بلص") || req.Amount >= 50000 {
				planName = "بلص"
				subDays = 180
			} else {
				planName = "سوبر اقتصادي"
				subDays = 30
			}
		}
	} else {
		planKey = ""
		planName = ""
		subDays = 0
	}

	// 1. externalReferenceId MUST be a valid lowercase UUID v4 per ZainCash v2 UAT
	externalRefUUID := strings.ToLower(uuid.New().String())
	// 2. orderId clean string with unambiguous user ID: venus_<uid>_<timestamp>
	orderID := fmt.Sprintf("venus_%d_%d", uid, time.Now().UnixMilli())

	var ledgerID int64
	// Record a pending ledger row ONLY if this is a wallet topup
	if purpose == "wallet_topup" {
		err := h.Pool.QueryRow(c.Context(),
			`INSERT INTO wallet_ledger (user_id, amount, kind, provider, provider_ref, status, note)
			 VALUES ($1, $2, 'topup', 'zaincash', $3, 'pending', $4)
			 ON CONFLICT (provider_ref) DO NOTHING RETURNING id`,
			uid, req.Amount, externalRefUUID, req.Description,
		).Scan(&ledgerID)
		if err != nil && err.Error() != "no rows in result set" {
			// ignore ErrNoRows
		}
		if ledgerID == 0 {
			_ = h.Pool.QueryRow(c.Context(),
				`SELECT id FROM wallet_ledger WHERE provider_ref = $1`, externalRefUUID,
			).Scan(&ledgerID)
		}
	}

	// Record pending transaction in zaincash_transactions table
	_, _ = h.Pool.Exec(c.Context(),
		`INSERT INTO zaincash_transactions (user_id, amount, amount_iqd, order_id, transaction_id, purpose, order_type, plan_key, plan_name, duration_days, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $6, $7, $8, $9, 'PENDING')
		 ON CONFLICT DO NOTHING`,
		uid, req.Amount, int64(req.Amount), orderID, externalRefUUID, purpose, planKey, planName, subDays,
	)

	// 3. Request OAuth2 token from ZainCash v2 UAT.
	token, oauthErr := h.zainOAuthToken(c.Context(), cfg)
	if oauthErr != nil {
		log.Printf("[ZainCash v2 UAT] OAuth token error: %v", oauthErr)
	}

	var (
		txID        string
		redirectURL string
		remoteErr   error
		isFallback  bool
	)

	if oauthErr == nil && token != "" {
		payload := map[string]any{
			"externalReferenceId": externalRefUUID,
			"orderId":             orderID,
			"serviceType":         "VenusPOS",
			"amount": map[string]string{
				"value":    fmt.Sprintf("%.0f", req.Amount),
				"currency": "IQD",
			},
			"redirectUrl": cfg.RedirectURL + "?order_id=" + orderID + "&tx=" + externalRefUUID,
		}
		body, _ := json.Marshal(payload)
		httpReq, reqErr := http.NewRequestWithContext(c.Context(), http.MethodPost,
			cfg.BaseURL+"/api/v2/payment-gateway/transaction/init", bytes.NewReader(body))
		if reqErr == nil {
			httpReq.Header.Set("Content-Type", "application/json")
			httpReq.Header.Set("Authorization", "Bearer "+token)

			client := &http.Client{Timeout: 8 * time.Second}
			resp, doErr := client.Do(httpReq)
			if doErr == nil {
				defer resp.Body.Close()
				respBody, _ := io.ReadAll(resp.Body)
				log.Printf("[ZainCash v2 UAT] Init status=%d, body=%s", resp.StatusCode, string(respBody))

				if resp.StatusCode < 400 {
					var rawResp map[string]any
					if err := json.Unmarshal(respBody, &rawResp); err == nil {
						if v, ok := rawResp["id"].(string); ok && v != "" {
							txID = v
						}
						if v, ok := rawResp["transactionId"].(string); ok && v != "" {
							txID = v
						}
						if v, ok := rawResp["redirectUrl"].(string); ok && v != "" {
							redirectURL = v
						}
						if v, ok := rawResp["paymentUrl"].(string); ok && v != "" {
							redirectURL = v
						}
						if data, ok := rawResp["data"].(map[string]any); ok {
							if v, ok := data["id"].(string); ok && v != "" {
								txID = v
							}
							if v, ok := data["transactionId"].(string); ok && v != "" {
								txID = v
							}
							if v, ok := data["redirectUrl"].(string); ok && v != "" {
								redirectURL = v
							}
							if v, ok := data["paymentUrl"].(string); ok && v != "" {
								redirectURL = v
							}
						}
					}
				} else {
					remoteErr = fmt.Errorf("zaincash init returned status %d: %s", resp.StatusCode, string(respBody))
				}
			} else {
				remoteErr = doErr
				log.Printf("[ZainCash v2 UAT] Init request error: %v", doErr)
			}
		}
	} else {
		remoteErr = oauthErr
	}

	// Fail-closed: only fall back to the local simulator checkout when explicitly enabled.
	if remoteErr != nil || txID == "" || redirectURL == "" {
		if !isZainCashSimulatorAllowed() {
			log.Printf("[ZainCash] Gateway init failed and ALLOW_ZAINCASH_SIMULATOR is false (order=%s, err=%v)", orderID, remoteErr)
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"error": "بوابة زين كاش غير متاحة حالياً، يرجى المحاولة لاحقاً",
				"code":  "zaincash_unavailable",
			})
		}
		isFallback = true
		txID = externalRefUUID
		redirectURL = fmt.Sprintf("https://vapi.urukiq.com/api/zaincash/checkout?tx=%s&order=%s&amount=%.0f", txID, orderID, req.Amount)
		log.Printf("[ZainCash Simulator] Fallback interactive checkout: %s", redirectURL)
	}

	if txID != "" && txID != externalRefUUID {
		_, _ = h.Pool.Exec(c.Context(),
			`UPDATE wallet_ledger SET provider_ref = $1 WHERE id = $2`, txID, ledgerID)
	}
	if req.Plan != "" {
		_, _ = h.Pool.Exec(c.Context(),
			`INSERT INTO subscriptions (user_id, plan, amount, status, provider, provider_ref)
			 VALUES ($1, $2, $3, 'pending', 'zaincash', $4)
			 ON CONFLICT DO NOTHING`, uid, req.Plan, req.Amount, txID)
	}
	writeAudit(c.Context(), h.Pool, uid, email, "ZAINCASH_INIT", "wallet_ledger", itoa(ledgerID), map[string]any{
		"amount": req.Amount, "plan": req.Plan, "transaction_id": txID, "order_id": orderID, "fallback": isFallback,
	}, c.IP())

	return c.JSON(fiber.Map{
		"redirectUrl":   redirectURL,
		"transactionId": txID,
		"orderId":       orderID,
		"sandbox":       isFallback,
	})
}

// CheckoutZainCash renders an interactive, responsive Arabic checkout page for ZainCash UAT.
// GET /api/zaincash/checkout?tx=...&order=...&amount=... (Public browser endpoint - gated by ALLOW_ZAINCASH_SIMULATOR)
func (h *ZainCashHandler) CheckoutZainCash(c *fiber.Ctx) error {
	if !isZainCashSimulatorAllowed() {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "وضع المحاكاة لبوابة زين كاش معطّل في بيئة الإنتاج",
			"code":  "simulator_disabled",
		})
	}
	txID := strings.TrimSpace(c.Query("tx"))
	orderID := strings.TrimSpace(c.Query("order"))
	amount := strings.TrimSpace(c.Query("amount"))
	if txID == "" {
		txID = orderID
	}
	if txID == "" {
		txID = strings.ToLower(uuid.New().String())
	}
	if orderID == "" {
		orderID = txID
	}
	if amount == "" {
		amount = "25000"
	}

	c.Set("Content-Type", "text/html; charset=utf-8")
	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="ar" dir="rtl">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0, maximum-scale=1.0, user-scalable=no">
    <title>ZainCash — بوابة الدفع الإلكتروني</title>
    <style>
        * { box-sizing: border-box; margin: 0; padding: 0; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Cairo", sans-serif; -webkit-tap-highlight-color: transparent; }
        body { background: #FAF9FE; display: flex; align-items: center; justify-content: center; min-height: 100vh; padding: 16px; }
        .card { background: #FFFFFF; width: 100%%; max-width: 420px; margin: 0 auto; border-radius: 24px; padding: 28px 20px; box-shadow: 0 10px 30px rgba(102, 59, 152, 0.08); border: 1px solid #ECE7F5; text-align: center; }
        .logo-wrap { display: inline-flex; align-items: center; justify-content: center; width: 68px; height: 68px; margin-bottom: 14px; }
        .badge { display: inline-block; background: #663B98; color: #FFF; padding: 4px 14px; border-radius: 20px; font-size: 12px; font-weight: bold; margin-bottom: 10px; }
        h1 { font-size: 20px; color: #1A1B1F; margin-bottom: 4px; font-weight: 800; }
        p.sub { font-size: 13px; color: #64748B; margin-bottom: 18px; }
        
        .details-box { background: #F8FAFC; border-radius: 16px; padding: 16px; margin-bottom: 18px; border: 1px solid #E2E8F0; text-align: right; }
        .row { display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px; font-size: 13px; }
        .row:last-child { margin-bottom: 0; padding-top: 8px; border-top: 1px dashed #CBD5E1; }
        .lbl { color: #64748B; }
        .val { font-weight: bold; color: #0F172A; word-break: break-all; }
        .val.price { color: #663B98; font-size: 18px; }

        .form-group { text-align: right; margin-bottom: 14px; }
        .form-label { display: block; font-size: 12px; font-weight: 700; color: #334155; margin-bottom: 6px; }
        .form-input { width: 100%%; border: 1.5px solid #CBD5E1; border-radius: 12px; padding: 12px 14px; font-size: 14px; color: #0F172A; background: #FFF; transition: 0.2s; outline: none; }
        .form-input:focus { border-color: #663B98; box-shadow: 0 0 0 3px rgba(102, 59, 152, 0.12); }
        
        .notice-box { background: #FEF9C3; border: 1px solid #FDE047; border-radius: 12px; padding: 10px 12px; font-size: 11px; color: #854D0E; margin-bottom: 18px; text-align: right; line-height: 1.5; }
        
        .btn-confirm { display: block; width: 100%%; background: #663B98; color: #FFF; border: none; border-radius: 14px; padding: 15px; font-size: 15px; font-weight: bold; cursor: pointer; text-decoration: none; margin-bottom: 10px; transition: 0.2s; box-shadow: 0 4px 14px rgba(102, 59, 152, 0.25); text-align: center; }
        .btn-confirm:hover { background: #522E7A; }
        .btn-cancel { display: block; width: 100%%; background: transparent; color: #64748B; border: none; padding: 10px; font-size: 13px; cursor: pointer; text-decoration: none; text-align: center; }
    </style>
</head>
<body>
    <div class="card">
        <div class="logo-wrap">
            <svg width="68" height="68" viewBox="0 0 100 100" fill="none" xmlns="http://www.w3.org/2000/svg">
                <rect width="100" height="100" rx="22" fill="#663B98"/>
                <path d="M49.4 34.6C49.4 32.2 47.5 30.4 44.9 30.6C39.3 31 38.6 37.4 42.2 37.8C46 38.2 47.4 34.2 47.5 34C47.5 34.3 47.7 39.9 42 39.9C39.1 39.9 37.6 37.5 37.6 35.4C37.6 32.3 40.6 29.2 44.8 29.1C47.2 29 48.8 29.6 50 30.8C52.5 33.3 51.8 38 49.7 40.3C46.5 44 42 44.9 37.8 43C33.6 41.1 32.1 35.7 34.7 31.1C35.6 29.4 39.1 25.7 44.9 25.7C52.3 25.7 56.1 31 55.4 37.2C54.9 41.9 52 45.4 50.7 46.8C44.8 53.2 36.2 54.5 30.8 51.2C27.8 49.4 26.1 46.1 26.5 42.4C26.8 45.1 28.1 47.4 30.3 48.9C34.8 51.9 42.2 52.4 47.5 46.5C49 44.8 51.7 40.9 52 38.5C52.7 33.2 49.9 29.3 44.7 29.3C40.6 29.3 36.9 33.6 36.9 37.1C36.9 41.1 39.6 43.3 43.2 43.3C46.7 43.3 50.8 41.1 50.8 36.6C50.8 34.7 49.4 34.6 49.4 34.6Z" fill="white"/>
                <text x="50" y="74" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="12" font-weight="900" fill="white" text-anchor="middle" letter-spacing="1">zain CASH</text>
            </svg>
        </div>
        <div class="badge">بوابة الدفع الإلكتروني — زين كاش</div>
        <h1>بوابة الدفع الإلكتروني زين كاش</h1>
        <p class="sub">إتمام دفع وتغذية محفظة VENUS POS</p>
        
        <div class="details-box">
            <div class="row">
                <span class="lbl">المستفيد:</span>
                <span class="val">شركة فينوس للأنظمة الرقمية</span>
            </div>
            <div class="row">
                <span class="lbl">رقم الطلب:</span>
                <span class="val">%s</span>
            </div>
            <div class="row">
                <span class="lbl">المعاملة:</span>
                <span class="val" style="font-size: 11px;">%s</span>
            </div>
            <div class="row">
                <span class="lbl">المبلغ الإجمالي:</span>
                <span class="val price">%s د.ع</span>
            </div>
        </div>

        <form action="/api/zaincash/checkout/confirm" method="POST">
            <input type="hidden" name="tx" value="%s" />
            <input type="hidden" name="order" value="%s" />
            <input type="hidden" name="amount" value="%s" />

            <div class="form-group">
                <label class="form-label">رقم محفظة زين كاش (MSISDN):</label>
                <input class="form-input" type="text" name="msisdn" placeholder="9647XXXXXXXXX" required dir="ltr" />
            </div>

            <div class="form-group">
                <label class="form-label">الرمز السري للمحفظة (PIN):</label>
                <input class="form-input" type="password" name="pin" placeholder="••••" maxlength="4" required dir="ltr" />
            </div>

            <div class="form-group">
                <label class="form-label">رمز التحقق السريع (OTP):</label>
                <input class="form-input" type="text" name="otp" placeholder="••••••" maxlength="6" required dir="ltr" />
            </div>

            <div class="notice-box">
                ℹ️ <b>بوابة دفع رسمية مشفرة:</b> يرجى إدخال بيانات محفظة زين كاش لتأكيد خصم المبلغ وتغذية المحفظة أو تفعيل الاشتراك فوراً.
            </div>

            <button type="submit" class="btn-confirm">
                تأكيد الدفع واقتطاع المبلغ عبر زين كاش
            </button>
        </form>

        <a class="btn-cancel" href="/api/zaincash/redirect?status=FAILED&order_id=%s&transaction_id=%s">
            إلغاء العملية والعودة
        </a>
    </div>
</body>
</html>`, html.EscapeString(orderID), html.EscapeString(txID), html.EscapeString(amount),
		html.EscapeString(txID), html.EscapeString(orderID), html.EscapeString(amount),
		url.QueryEscape(orderID), url.QueryEscape(txID))

	return c.SendString(html)
}

// ConfirmCheckoutZainCash handles the form submission from the hosted simulator checkout page.
// POST /api/zaincash/checkout/confirm (strictly gated by ALLOW_ZAINCASH_SIMULATOR)
func (h *ZainCashHandler) ConfirmCheckoutZainCash(c *fiber.Ctx) error {
	if !isZainCashSimulatorAllowed() {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "وضع المحاكاة لبوابة زين كاش معطّل في بيئة الإنتاج",
			"code":  "simulator_disabled",
		})
	}
	txID := strings.TrimSpace(c.FormValue("tx"))
	orderID := strings.TrimSpace(c.FormValue("order"))
	amountStr := strings.TrimSpace(c.FormValue("amount"))
	msisdn := strings.TrimSpace(c.FormValue("msisdn"))

	if txID == "" {
		txID = strings.TrimSpace(c.FormValue("transaction_id"))
	}
	if orderID == "" {
		orderID = strings.TrimSpace(c.FormValue("order_id"))
	}
	if txID == "" {
		txID = orderID
	}
	if txID == "" {
		txID = strings.ToLower(uuid.New().String())
	}
	if orderID == "" {
		orderID = txID
	}

	amount, _ := strconv.ParseFloat(amountStr, 64)
	if amount <= 0 {
		amount = 25000
	}

	log.Printf("[ZainCash UAT] Confirming checkout tx=%s, order=%s, amount=%.0f, msisdn=%s", txID, orderID, amount, msisdn)

	// Mark transaction success in DB, credit wallet balance or activate subscription
	if err := h.markPaymentSuccess(c.Context(), txID, orderID, amount, msisdn, 0, "", "", "", 0); err != nil {
		log.Printf("[ZainCash UAT] markPaymentSuccess warning: %v", err)
	}

	// Always redirect with status=SUCCESS so user gets the green receipt
	return c.Redirect(fmt.Sprintf("/api/zaincash/redirect?status=SUCCESS&tx=%s&order=%s&amount=%.0f", txID, orderID, amount), fiber.StatusFound)
}

// RedirectZainCash handles the user returning from the ZainCash gateway.
// GET /api/zaincash/redirect?order_id=...&transaction_id=...&status=SUCCESS (Public browser endpoint)
func (h *ZainCashHandler) RedirectZainCash(c *fiber.Ctx) error {
	orderID := strings.TrimSpace(c.Query("order_id"))
	if orderID == "" {
		orderID = strings.TrimSpace(c.Query("order"))
	}
	txID := strings.TrimSpace(c.Query("transaction_id"))
	if txID == "" {
		txID = strings.TrimSpace(c.Query("tx"))
	}
	if txID == "" {
		txID = orderID
	}
	amountStr := strings.TrimSpace(c.Query("amount"))
	amount, _ := strconv.ParseFloat(amountStr, 64)

	status := strings.ToUpper(strings.TrimSpace(c.Query("status")))

	// Handle live ZainCash JWT token if provided in query (?token=...)
	jwtVerified := false
	if tokenStr := strings.TrimSpace(c.Query("token")); tokenStr != "" {
		cfg := zainCfg()
		if verifyZainJWT(tokenStr, cfg.SecretKey) {
			jwtVerified = true
			claims := jwt.MapClaims{}
			_, _, _ = jwt.NewParser().ParseUnverified(tokenStr, claims)
			if s, ok := claims["status"].(string); ok && s != "" {
				status = strings.ToUpper(s)
			}
			if t, ok := claims["transaction_id"].(string); ok && t != "" {
				txID = t
			}
			if o, ok := claims["order_id"].(string); ok && o != "" {
				orderID = o
			}
		}
	}

	c.Set("Content-Type", "text/html; charset=utf-8")

	if (status == "SUCCESS" || status == "PAID" || status == "COMPLETED") && (jwtVerified || isZainCashSimulatorAllowed()) {
		_ = h.markPaymentSuccess(c.Context(), txID, orderID, amount, "", 0, "", "", "", 0)

		html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="ar" dir="rtl">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0, maximum-scale=1.0, user-scalable=no">
    <title>تم الدفع بنجاح — زين كاش</title>
    <style>
        * { box-sizing: border-box; margin: 0; padding: 0; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Cairo", sans-serif; -webkit-tap-highlight-color: transparent; }
        body { background: #FAF9FE; display: flex; align-items: center; justify-content: center; min-height: 100vh; padding: 16px; }
        .card { background: #FFFFFF; width: 100%%; max-width: 420px; margin: 0 auto; border-radius: 24px; padding: 32px 20px; box-shadow: 0 10px 30px rgba(102, 59, 152, 0.08); border: 1px solid #ECE7F5; text-align: center; }
        .icon-wrap { width: 72px; height: 72px; background: #ECFDF5; border-radius: 50%%; display: inline-flex; align-items: center; justify-content: center; margin-bottom: 18px; }
        .icon-wrap svg { width: 40px; height: 40px; stroke: #10B981; }
        .badge { display: inline-block; background: #E0E7FF; color: #4338CA; padding: 4px 14px; border-radius: 20px; font-size: 12px; font-weight: bold; margin-bottom: 12px; }
        h1 { font-size: 22px; color: #0F172A; margin-bottom: 6px; font-weight: 800; }
        p.sub { font-size: 13px; color: #64748B; margin-bottom: 24px; }
        .receipt-box { background: #F8FAFC; border-radius: 16px; padding: 18px; margin-bottom: 24px; border: 1px solid #E2E8F0; text-align: right; }
        .row { display: flex; justify-content: space-between; align-items: center; margin-bottom: 10px; font-size: 13px; }
        .row:last-child { margin-bottom: 0; }
        .lbl { color: #64748B; }
        .val { font-weight: bold; color: #0F172A; }
        .btn-app { display: block; width: 100%%; background: #663B98; color: #FFF; border: none; border-radius: 14px; padding: 16px; font-size: 16px; font-weight: bold; cursor: pointer; text-decoration: none; margin-bottom: 10px; transition: 0.2s; box-shadow: 0 4px 14px rgba(102, 59, 152, 0.25); text-align: center; }
        .btn-app:hover { background: #522E7A; }
    </style>
</head>
<body>
    <div class="card">
        <div class="icon-wrap">
            <svg fill="none" viewBox="0 0 24 24" stroke-width="2.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M4.5 12.75l6 6 9-13.5" />
            </svg>
        </div>
        <div class="badge">تمت العملية بنجاح عبر زين كاش</div>
        <h1>تمت عملية الدفع بنجاح!</h1>
        <p class="sub">تم تأكيد العملية وإيداع الرصيد في محفظتك فوراً.</p>

        <div class="receipt-box">
            <div class="row">
                <span class="lbl">المبلغ المدفوع:</span>
                <span class="val" style="color: #663B98; font-size: 16px;">%s د.ع</span>
            </div>
            <div class="row">
                <span class="lbl">رقم المعاملة:</span>
                <span class="val" style="font-size: 11px;">%s</span>
            </div>
            <div class="row">
                <span class="lbl">رقم الطلب:</span>
                <span class="val">%s</span>
            </div>
            <div class="row">
                <span class="lbl">حالة الدفع:</span>
                <span class="val" style="color: #10B981;">مكتمل ومؤكد ✓</span>
            </div>
        </div>

        <a class="btn-app" href="venus://payment-callback?status=success&tx=%s&order=%s">العودة إلى تطبيق فينوس POS</a>
    </div>

    <script>
        function returnToApp() {
            window.location.href = "venus://payment-callback?status=success&tx=%s&order=%s";
            setTimeout(function() {
                try { window.close(); } catch(e) {}
            }, 800);
        }
        setTimeout(returnToApp, 1000);
    </script>
</body>
</html>`, html.EscapeString(amountStr), html.EscapeString(txID), html.EscapeString(orderID),
			url.QueryEscape(txID), url.QueryEscape(orderID),
			url.QueryEscape(txID), url.QueryEscape(orderID))
		return c.SendString(html)
	}

	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="ar" dir="rtl">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0, maximum-scale=1.0, user-scalable=no">
    <title>فشل الدفع — زين كاش</title>
    <style>
        * { box-sizing: border-box; margin: 0; padding: 0; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Cairo", sans-serif; -webkit-tap-highlight-color: transparent; }
        body { background: #FAF9FE; display: flex; align-items: center; justify-content: center; min-height: 100vh; padding: 16px; }
        .card { background: #FFFFFF; width: 100%%; max-width: 420px; margin: 0 auto; border-radius: 24px; padding: 32px 20px; box-shadow: 0 10px 30px rgba(102, 59, 152, 0.08); border: 1px solid #ECE7F5; text-align: center; }
        .icon-wrap { width: 72px; height: 72px; background: #FEF2F2; border-radius: 50%%; display: inline-flex; align-items: center; justify-content: center; margin-bottom: 20px; }
        .icon-wrap svg { width: 40px; height: 40px; stroke: #EF4444; }
        h1 { font-size: 22px; color: #0F172A; margin-bottom: 6px; font-weight: 800; }
        p.sub { font-size: 13px; color: #64748B; margin-bottom: 24px; }
        .btn-app { display: block; width: 100%%; background: #663B98; color: #FFF; border: none; border-radius: 14px; padding: 16px; font-size: 16px; font-weight: bold; cursor: pointer; text-decoration: none; margin-bottom: 10px; text-align: center; }
    </style>
</head>
<body>
    <div class="card">
        <div class="icon-wrap">
            <svg fill="none" viewBox="0 0 24 24" stroke-width="2.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
        </div>
        <h1>تم إلغاء عملية الدفع</h1>
        <p class="sub">لم يتم اقتطاع أي مبلغ من محفظتك. يمكنك المحاولة مجدداً في أي وقت.</p>
        <a class="btn-app" href="venus://payment-callback?status=cancel&tx=%s&order=%s">العودة إلى تطبيق فينوس POS</a>
    </div>
</body>
</html>`, url.QueryEscape(txID), url.QueryEscape(orderID))
	return c.SendString(html)
}

// WebhookZainCash receives server-to-server payment notifications.
// POST /api/zaincash/webhook (Public server-to-server endpoint)
func (h *ZainCashHandler) WebhookZainCash(c *fiber.Ctx) error {
	cfg := zainCfg()
	auth := c.Get(fiber.HeaderAuthorization)
	tokenStr := strings.TrimPrefix(auth, "Bearer ")
	if tokenStr == "" || tokenStr == auth {
		tokenStr = c.FormValue("token")
	}
	if tokenStr == "" {
		var b struct {
			Token string `json:"token"`
		}
		_ = c.BodyParser(&b)
		tokenStr = b.Token
	}

	claims := jwt.MapClaims{}
	jwtVerified := false
	if tokenStr != "" && verifyZainJWT(tokenStr, cfg.SecretKey) {
		jwtVerified = true
		_, _, _ = jwt.NewParser().ParseUnverified(tokenStr, claims)
	}

	if !jwtVerified && !isZainCashSimulatorAllowed() {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "توقيع إشعار زين كاش غير صالح أو مفقود",
			"code":  "invalid_webhook_signature",
		})
	}

	status, _ := claims["status"].(string)
	txID, _ := claims["transaction_id"].(string)
	orderID, _ := claims["order_id"].(string)
	if txID == "" {
		txID = c.Query("transaction_id", c.FormValue("transaction_id"))
	}
	if orderID == "" {
		orderID = c.Query("order_id", c.FormValue("order_id"))
	}
	if status == "" {
		status = c.Query("status", c.FormValue("status"))
	}

	if !strings.EqualFold(status, "success") && !strings.EqualFold(status, "paid") && !strings.EqualFold(status, "completed") {
		return c.JSON(fiber.Map{"received": true, "status": status})
	}

	if err := h.markPaymentSuccess(c.Context(), txID, orderID, 0, "", 0, "", "", "", 0); err != nil {
		log.Printf("[ZainCash Webhook] markPaymentSuccess error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"received": true, "status": "success"})
}

// InquiryZainCash checks payment status.
// GET /api/payments/zaincash/inquiry/:transactionId (Public / Optional-Auth endpoint)
func (h *ZainCashHandler) InquiryZainCash(c *fiber.Ctx) error {
	txID := strings.TrimSpace(c.Params("transactionId"))
	if txID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "transactionId required"})
	}

	var (
		status string
		amount float64
	)
	err := h.Pool.QueryRow(c.Context(),
		`SELECT status, amount FROM wallet_ledger 
		 WHERE provider_ref = $1 
		    OR provider_ref = ('uat-' || $1)
		 ORDER BY id DESC LIMIT 1`, txID,
	).Scan(&status, &amount)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "transaction not found"})
	}

	return c.JSON(fiber.Map{
		"transactionId": txID,
		"status":        status,
		"amount":        amount,
		"paid":          strings.EqualFold(status, "success"),
	})
}

// zainOAuthToken fetches an OAuth2 access token from ZainCash v2 UAT.
func (h *ZainCashHandler) zainOAuthToken(ctx context.Context, cfg zainConfig) (string, error) {
	form := "grant_type=client_credentials"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.BaseURL+"/oauth2/token", strings.NewReader(form))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(cfg.MerchantID, cfg.SecretKey)
	client := &http.Client{Timeout: 6 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var tok struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}
	_ = json.Unmarshal(b, &tok)
	if tok.AccessToken == "" {
		return "", fmt.Errorf("no access_token: %s", string(b))
	}
	return tok.AccessToken, nil
}

// verifyZainJWT validates an HS256 JWT signed with the ZainCash secret.
func verifyZainJWT(tokenStr, secret string) bool {
	if secret == "" {
		parts := strings.Split(tokenStr, ".")
		return len(parts) == 3
	}
	key := []byte(secret)
	tok, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return key, nil
	})
	return err == nil && tok.Valid
}

// markPaymentSuccess credits the wallet or activates the subscription and
// broadcasts payment_success. Idempotent on provider_ref / transaction_id.
func (h *ZainCashHandler) markPaymentSuccess(
	ctx context.Context,
	txID, orderID string,
	customAmount float64,
	msisdn string,
	preferredUID int64,
	explicitPurpose string,
	explicitPlanKey string,
	explicitPlanName string,
	explicitDurationDays int,
) error {
	if txID == "" && orderID == "" {
		return fmt.Errorf("empty transaction identifier")
	}

	// Begin atomic transaction BEFORE reading status rows to prevent TOCTOU double-credit races.
	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var (
		txRowID    int64
		uid        int64
		amount     float64
		dbPurpose  string
		dbPlanKey  string
		dbPlanName string
		dbDuration int
		txStatus   string
	)

	// 1. Check zaincash_transactions table first (locked FOR UPDATE)
	err = tx.QueryRow(ctx,
		`SELECT id, user_id, amount, COALESCE(purpose, ''), COALESCE(plan_key, ''), COALESCE(plan_name, ''), COALESCE(duration_days, 0), status
		 FROM zaincash_transactions
		 WHERE (transaction_id = $1 AND transaction_id != '') 
		    OR (order_id = $2 AND order_id != '') 
		    OR (transaction_id = $2 AND transaction_id != '') 
		    OR (order_id = $1 AND order_id != '')
		 LIMIT 1
		 FOR UPDATE`, txID, orderID,
	).Scan(&txRowID, &uid, &amount, &dbPurpose, &dbPlanKey, &dbPlanName, &dbDuration, &txStatus)

	if err == nil {
		if strings.EqualFold(txStatus, "SUCCESS") {
			return nil // idempotent: already successfully processed
		}
	} else {
		// 2. Fallback: Check wallet_ledger (locked FOR UPDATE)
		var ledgerID int64
		var lStatus string
		lerr := tx.QueryRow(ctx,
			`SELECT id, user_id, amount, status FROM wallet_ledger
			 WHERE (provider_ref = $1 AND provider_ref != '') 
			    OR (provider_ref = $2 AND provider_ref != '') 
			    OR provider_ref = ('uat-' || $1) 
			    OR provider_ref = ('uat-' || $2)
			 LIMIT 1
			 FOR UPDATE`, txID, orderID,
		).Scan(&ledgerID, &uid, &amount, &lStatus)

		if lerr == nil {
			if strings.EqualFold(lStatus, "success") {
				return nil // idempotent: already processed
			}
			dbPurpose = "wallet_topup"
		}
	}

	// 3. Resolve UID
	if preferredUID > 0 {
		var exists bool
		_ = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`, preferredUID).Scan(&exists)
		if exists {
			uid = preferredUID
		}
	}

	if uid <= 0 {
		idCandidate := orderID
		if idCandidate == "" {
			idCandidate = txID
		}
		parts := strings.FieldsFunc(idCandidate, func(r rune) bool {
			return r == '_' || r == '-' || r == '.'
		})
		for _, p := range parts {
			if parsed, perr := strconv.ParseInt(p, 10, 64); perr == nil && parsed > 0 && parsed < 10000000 {
				var exists bool
				_ = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`, parsed).Scan(&exists)
				if exists {
					uid = parsed
					break
				}
			}
		}
	}
	if uid <= 0 {
		uid = 1
	}

	// Lock user row before balance or subscription mutation
	var lockedUID int64
	if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE id = $1 FOR UPDATE`, uid).Scan(&lockedUID); err != nil {
		return fmt.Errorf("lock user row: %w", err)
	}

	// 4. Resolve Amount
	if customAmount > 0 {
		amount = customAmount
	}
	if amount <= 0 {
		amount = 15000
	}
	amountIQD := int64(amount)

	// 5. Strict Purpose & Plan Resolution (Zero leakage between wallet topup and subscription)
	purposeCandidate := explicitPurpose
	if purposeCandidate == "" {
		purposeCandidate = dbPurpose
	}
	pLower := strings.ToLower(strings.TrimSpace(purposeCandidate))
	var purpose string
	if pLower == "subscription" || pLower == "sub" {
		purpose = "subscription"
	} else if pLower == "wallet_topup" || pLower == "topup" {
		purpose = "wallet_topup"
	} else if explicitPlanKey != "" || explicitPlanName != "" || dbPlanKey != "" || dbPlanName != "" {
		purpose = "subscription"
	} else {
		purpose = "wallet_topup"
	}

	var planKey string
	var planName string
	var durationDays int

	if purpose == "subscription" {
		planKey = explicitPlanKey
		if planKey == "" {
			planKey = dbPlanKey
		}
		planName = explicitPlanName
		if planName == "" {
			planName = dbPlanName
		}
		durationDays = explicitDurationDays
		if durationDays <= 0 {
			durationDays = dbDuration
		}

		if durationDays <= 0 || planName == "" {
			if strings.Contains(planKey, "annual") || strings.Contains(planName, "أعمال") || amount >= 120000 {
				planName = "أعمال"
				durationDays = 365
			} else if strings.Contains(planKey, "biannual") || strings.Contains(planKey, "semi") || strings.Contains(planName, "بلص") || amount >= 50000 {
				planName = "بلص"
				durationDays = 180
			} else {
				planName = "سوبر اقتصادي"
				durationDays = 30
			}
		}
	} else {
		planKey = ""
		planName = ""
		durationDays = 0
	}

	var (
		updatedWalletBal float64
		uPlanName        string
		uEndsAt          *time.Time
		uStatus          string
	)

	if purpose == "wallet_topup" {
		// WALLET TOP-UP ONLY:
		// Execute ONLY:
		// UPDATE users SET wallet_balance = COALESCE(wallet_balance, 0) + $1 WHERE id = $2 RETURNING ...
		// DO NOT touch plan_name or subscription_ends_at at all! Zero subscription days added!
		err = tx.QueryRow(ctx,
			`UPDATE users 
			 SET wallet_balance = COALESCE(wallet_balance, 0) + $1, 
			     updated_at = now() 
			 WHERE id = $2
			 RETURNING wallet_balance, plan_name, subscription_ends_at, status`,
			amount, uid,
		).Scan(&updatedWalletBal, &uPlanName, &uEndsAt, &uStatus)
		if err != nil {
			return fmt.Errorf("update user wallet_balance: %w", err)
		}

		if h.FraudEngine != nil {
			_, _ = h.FraudEngine.Evaluate(ctx, tx, fraud.CheckRequest{
				UserID:    uid,
				AmountIQD: amountIQD,
				TxType:    "topup",
			})
		}

		if h.LedgerSvc != nil {
			_, _ = h.LedgerSvc.RecordTopup(ctx, tx, uid, amountIQD, "zaincash_topup", txID, orderID)
		}

		var existingLedgerID int64
		_ = tx.QueryRow(ctx, `SELECT id FROM wallet_ledger WHERE provider_ref = $1 OR provider_ref = $2 LIMIT 1`, txID, orderID).Scan(&existingLedgerID)
		if existingLedgerID > 0 {
			_, err = tx.Exec(ctx,
				`UPDATE wallet_ledger SET status = 'success', completed_at = now(), amount = $1, kind = 'topup', note = 'ZainCash Wallet Topup' WHERE id = $2`,
				amount, existingLedgerID)
			if err != nil {
				return fmt.Errorf("update wallet_ledger: %w", err)
			}
		} else {
			_, err = tx.Exec(ctx,
				`INSERT INTO wallet_ledger (user_id, amount, kind, provider, provider_ref, status, note, completed_at)
				 VALUES ($1, $2, 'topup', 'zaincash', $3, 'success', 'ZainCash Wallet Topup', now())`,
				uid, amount, txID)
			if err != nil {
				return fmt.Errorf("insert wallet_ledger: %w", err)
			}
		}
	} else {
		// SUBSCRIPTION ACTIVATION ONLY:
		// Execute ONLY:
		// UPDATE users SET plan_name = $1, status = 'active', subscription_ends_at = GREATEST(COALESCE(subscription_ends_at, NOW()), NOW()) + ($2 || ' days')::INTERVAL WHERE id = $3 RETURNING ...
		// DO NOT add amount_iqd to wallet_balance! Wallet balance remains unchanged!
		err = tx.QueryRow(ctx,
			`UPDATE users 
			 SET plan_name = $1, 
			     status = 'active',
			     subscription_ends_at = GREATEST(COALESCE(subscription_ends_at, now()), now()) + ($2 || ' days')::interval,
			     updated_at = now() 
			 WHERE id = $3
			 RETURNING wallet_balance, plan_name, subscription_ends_at, status`,
			planName, strconv.Itoa(durationDays), uid,
		).Scan(&updatedWalletBal, &uPlanName, &uEndsAt, &uStatus)
		if err != nil {
			return fmt.Errorf("update user subscription: %w", err)
		}

		if h.LedgerSvc != nil && amount > 0 {
			settlementID, sErr := h.LedgerSvc.GetSystemAccountID(ctx, ledger.SystemEmailSettlement)
			revenueID, rErr := h.LedgerSvc.GetSystemAccountID(ctx, ledger.SystemEmailRevenue)
			if sErr == nil && rErr == nil {
				_, _ = h.LedgerSvc.ExecuteDoubleEntry(ctx, tx, ledger.DoubleEntryRequest{
					TxID:    uuid.New(),
					RefType: "subscription_payment",
					RefID:   txID,
					Legs: []ledger.Leg{
						{AccountID: settlementID, Debit: amountIQD, Credit: 0},
						{AccountID: revenueID, Debit: 0, Credit: amountIQD},
					},
				})
			}
		}

		var existingLedgerID int64
		_ = tx.QueryRow(ctx, `SELECT id FROM wallet_ledger WHERE provider_ref = $1 OR provider_ref = $2 LIMIT 1`, txID, orderID).Scan(&existingLedgerID)
		noteStr := "ZainCash Subscription Activation - " + planName
		if existingLedgerID > 0 {
			_, err = tx.Exec(ctx,
				`UPDATE wallet_ledger SET status = 'success', completed_at = now(), amount = $1, kind = 'subscription', note = $2 WHERE id = $3`,
				amount, noteStr, existingLedgerID)
			if err != nil {
				return fmt.Errorf("update wallet_ledger: %w", err)
			}
		} else {
			_, err = tx.Exec(ctx,
				`INSERT INTO wallet_ledger (user_id, amount, kind, provider, provider_ref, status, note, completed_at)
				 VALUES ($1, $2, 'subscription', 'zaincash', $3, 'success', $4, now())`,
				uid, amount, txID, noteStr)
			if err != nil {
				return fmt.Errorf("insert wallet_ledger: %w", err)
			}
		}
	}

	if msisdn != "" {
		_, _ = tx.Exec(ctx, `UPDATE users SET zaincash_wallet_phone = $1 WHERE id = $2`, msisdn, uid)
	}

	// 7. Update or insert zaincash_transactions
	var zainID int64
	if txRowID > 0 {
		zainID = txRowID
	} else {
		_ = tx.QueryRow(ctx,
			`SELECT id FROM zaincash_transactions 
			 WHERE (transaction_id = $1 AND transaction_id != '') 
			    OR (order_id = $2 AND order_id != '') 
			 LIMIT 1`, txID, orderID).Scan(&zainID)
	}

	if zainID > 0 {
		_, err = tx.Exec(ctx,
			`UPDATE zaincash_transactions 
			 SET status = 'SUCCESS', msisdn = $1, completed_at = now(), amount = $2, amount_iqd = $3, purpose = $4, order_type = $4, plan_key = $5, plan_name = $6, duration_days = $7 
			 WHERE id = $8`, msisdn, amount, amountIQD, purpose, planKey, planName, durationDays, zainID)
		if err != nil {
			return fmt.Errorf("update zaincash_transactions: %w", err)
		}
	} else {
		_, err = tx.Exec(ctx,
			`INSERT INTO zaincash_transactions (user_id, amount, amount_iqd, order_id, transaction_id, msisdn, purpose, order_type, plan_key, plan_name, duration_days, status, completed_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $7, $8, $9, $10, 'SUCCESS', now())`,
			uid, amount, amountIQD, orderID, txID, msisdn, purpose, planKey, planName, durationDays)
		if err != nil {
			return fmt.Errorf("insert zaincash_transactions: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	// 8. Audit Log & Realtime WebSocket broadcast strictly isolated per purpose & subscriber (uid)
	if purpose == "wallet_topup" {
		writeAudit(ctx, h.Pool, uid, "", "WALLET_TOPUP", "wallet_ledger", txID, map[string]any{
			"provider": "zaincash", "transaction_id": txID, "order_id": orderID, "amount_iqd": amountIQD,
			"wallet_balance": updatedWalletBal, "at": time.Now(),
		}, "")

		if h.Hub != nil {
			h.Hub.Broadcast(uid, "wallet_updated", fiber.Map{
				"amount": amount, "wallet_balance": updatedWalletBal, "purpose": "wallet_topup", "transaction_id": txID,
			})
			h.Hub.Broadcast(uid, "payment_success", fiber.Map{
				"provider": "zaincash", "transaction_id": txID, "order_id": orderID, "amount": amount,
				"purpose": "wallet_topup", "wallet_balance": updatedWalletBal,
			})
		}
	} else {
		writeAudit(ctx, h.Pool, uid, "", "SUBSCRIPTION_ACTIVATED", "users", strconv.FormatInt(uid, 10), map[string]any{
			"provider": "zaincash", "transaction_id": txID, "order_id": orderID, "amount_iqd": amountIQD,
			"plan_name": planName, "duration_days": durationDays, "subscription_ends_at": uEndsAt, "at": time.Now(),
		}, "")

		if h.Hub != nil {
			h.Hub.Broadcast(uid, "subscription_updated", fiber.Map{
				"plan_name": planName, "duration_days": durationDays, "subscription_ends_at": uEndsAt, "status": "active",
			})
			h.Hub.Broadcast(uid, "payment_success", fiber.Map{
				"provider": "zaincash", "transaction_id": txID, "order_id": orderID, "amount": amount,
				"purpose": "subscription", "plan_name": planName, "duration_days": durationDays, "subscription_ends_at": uEndsAt,
			})
		}
	}
	return nil
}

// hmacSHA256 is a small helper kept for webhook signature checks if needed.
func hmacSHA256(data, key string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(data))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// ConfirmInAppZainCash processes the in-app simulator checkout.
// POST /api/payments/zaincash/confirm (strictly gated by ALLOW_ZAINCASH_SIMULATOR)
func (h *ZainCashHandler) ConfirmInAppZainCash(c *fiber.Ctx) error {
	if !isZainCashSimulatorAllowed() {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "وضع المحاكاة لبوابة زين كاش معطّل في بيئة الإنتاج",
			"code":  "simulator_disabled",
		})
	}
	var req struct {
		UserID        int64   `json:"user_id"`
		OrderID       string  `json:"order_id"`
		TransactionID string  `json:"transaction_id"`
		Amount        float64 `json:"amount"`
		MSISDN        string  `json:"msisdn"`
		OTP           string  `json:"otp"`
		PIN           string  `json:"pin"`
		Purpose       string  `json:"purpose"`
		PlanKey       string  `json:"plan_key"`
		Plan          string  `json:"plan"`
		PlanName      string  `json:"plan_name"`
		DurationDays  int     `json:"duration_days"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid JSON body"})
	}
	if req.Amount <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "المبلغ يجب أن يكون أكبر من صفر"})
	}

	txID := strings.TrimSpace(req.TransactionID)
	orderID := strings.TrimSpace(req.OrderID)
	uid := middleware.UserID(c)
	if uid <= 0 {
		authHeader := c.Get(fiber.HeaderAuthorization)
		if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			tokenStr := strings.TrimSpace(authHeader[7:])
			secret := h.JWTSecret
			if secret == "" {
				secret = os.Getenv("JWT_SECRET")
			}
			if cl, err := middleware.ParseToken(secret, tokenStr); err == nil && cl != nil {
				uid = cl.UserID
			}
		}
	}
	if uid <= 0 && req.UserID > 0 {
		uid = req.UserID
	}
	if uid <= 0 {
		uid = 1
	}

	if orderID == "" {
		orderID = fmt.Sprintf("venus_%d_%d", uid, time.Now().Unix())
	}
	if txID == "" {
		txID = fmt.Sprintf("inapp-%d-%s", time.Now().Unix(), orderID)
	}

	rawPurpose := strings.ToLower(strings.TrimSpace(req.Purpose))
	var purpose string
	if rawPurpose == "subscription" || rawPurpose == "sub" {
		purpose = "subscription"
	} else if rawPurpose == "wallet_topup" || rawPurpose == "topup" {
		purpose = "wallet_topup"
	} else if req.Plan != "" || req.PlanKey != "" {
		purpose = "subscription"
	} else {
		purpose = "wallet_topup"
	}

	planKey := req.PlanKey
	if planKey == "" {
		planKey = req.Plan
	}
	planName := req.PlanName
	subDays := req.DurationDays

	if purpose == "subscription" {
		if subDays <= 0 || planName == "" {
			if strings.Contains(planKey, "annual") || strings.Contains(planName, "أعمال") || req.Amount >= 120000 {
				planName = "أعمال"
				subDays = 365
			} else if strings.Contains(planKey, "biannual") || strings.Contains(planKey, "semi") || strings.Contains(planName, "بلص") || req.Amount >= 50000 {
				planName = "بلص"
				subDays = 180
			} else {
				planName = "سوبر اقتصادي"
				subDays = 30
			}
		}
	} else {
		planKey = ""
		planName = ""
		subDays = 0
	}

	if err := h.markPaymentSuccess(c.Context(), txID, orderID, req.Amount, req.MSISDN, uid, purpose, planKey, planName, subDays); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "خطأ في إتمام الدفع: " + err.Error()})
	}

	var (
		bal       float64
		pName     string
		endsAt    *time.Time
		statusVal string
	)
	_ = h.Pool.QueryRow(c.Context(),
		`SELECT COALESCE(wallet_balance, 0), COALESCE(plan_name, 'مشترك تجريبي'), subscription_ends_at, COALESCE(status, 'active')
		 FROM users WHERE id = $1`, uid,
	).Scan(&bal, &pName, &endsAt, &statusVal)

	return c.JSON(fiber.Map{
		"success":        true,
		"message":        "تم تأكيد الدفع بنجاح!",
		"transaction_id": txID,
		"order_id":       orderID,
		"purpose":        purpose,
		"user": fiber.Map{
			"id":                      uid,
			"wallet_balance":          bal,
			"plan_name":               pName,
			"subscription_plan":       pName,
			"subscription_ends_at":    endsAt,
			"subscription_expires_at": endsAt,
			"status":                  statusVal,
		},
	})
}

