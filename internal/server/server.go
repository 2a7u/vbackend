package server

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"

	"venus_backend/internal/admin"
	"venus_backend/internal/auth"
	"venus_backend/internal/backups"
	"venus_backend/internal/cards"
	"venus_backend/internal/config"
	"venus_backend/internal/debts"
	"venus_backend/internal/expenses"
	"venus_backend/internal/middleware"
	"venus_backend/internal/sims"
	"venus_backend/internal/subscriptions"
	"venus_backend/internal/vault"
	"venus_backend/internal/wallet"
	"venus_backend/internal/zaincash"
)

// New constructs the clean VENUS POS v2-clean Fiber application.
func New(pool *pgxpool.Pool, cfg config.Config) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      "VENUS POS API v2-clean",
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			status := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				status = e.Code
			}
			return middleware.Fail(c, status, "http_error", err.Error())
		},
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORSOrigins,
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	// Health checks verifying real PostgreSQL connectivity (/healthz and /health).
	healthHandler := func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.Context(), 3*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			return middleware.Fail(c, fiber.StatusServiceUnavailable, "db_unavailable", "قاعدة البيانات غير متاحة")
		}
		return middleware.OK(c, fiber.Map{"status": "ok"})
	}
	app.Get("/healthz", healthHandler)
	app.Get("/health", healthHandler)

	vaultCipher, err := vault.New(cfg.VoucherEncryptionKey)
	if err != nil {
		panic("invalid VOUCHER_ENCRYPTION_KEY: " + err.Error())
	}

	backupSvc := backups.NewService(pool, cfg.BackupWorkerURL, cfg.BackupIngestToken)

	authH := &auth.Handler{
		Pool:      pool,
		JWTSecret: cfg.JWTSecret,
		JWTTTL:    cfg.JWTTTL,
	}
	debtsH := &debts.Handler{Pool: pool}
	simsH := &sims.Handler{Pool: pool}
	expensesH := &expenses.Handler{Pool: pool}
	cardsH := &cards.Handler{Pool: pool, Vault: vaultCipher}
	walletH := &wallet.Handler{Pool: pool}
	subsH := &subscriptions.Handler{Pool: pool}
	adminH := &admin.Handler{
		Pool:    pool,
		Vault:   vaultCipher,
		Backups: backupSvc,
		Cfg:     cfg,
	}
	zcH := &zaincash.Handler{
		Pool: pool,
		Cfg: zaincash.Config{
			Secret:         cfg.ZainCashSecret,
			MerchantID:     cfg.ZainCashMerchantID,
			Msisdn:         cfg.ZainCashMsisdn,
			APIURL:         cfg.ZainCashAPIURL,
			RedirectURL:    cfg.ZainCashRedirectURL,
			AllowSimulator: cfg.AllowZainCashSimulator,
		},
	}

	v2 := app.Group("/api/v2")
	v2.Post("/auth/register", authH.Register)
	v2.Post("/auth/login", authH.Login)

	// Public Phase 3 & Phase 4 endpoints
	v2.Get("/subscriptions/plans", subsH.ListPlans)
	v2.Get("/app-release", adminH.AppRelease)
	v2.Get("/config/public", adminH.PublicConfig)
	v2.Post("/payments/zaincash/webhook", zcH.Webhook)
	v2.Get("/payments/zaincash/redirect", zcH.Redirect)
	v2.Post("/payments/zaincash/simulator", zcH.Simulator)

	protected := v2.Group("", middleware.RequireAuth(cfg.JWTSecret))
	protected.Get("/auth/me", authH.Me)

	protected.Get("/debts", debtsH.List)
	protected.Post("/debts", debtsH.Upsert)
	protected.Put("/debts/:client_id", debtsH.Update)
	protected.Delete("/debts/:client_id", debtsH.SoftDelete)
	protected.Post("/debts/:client_id/payments", debtsH.AddPayment)
	protected.Get("/debts/:client_id/payments", debtsH.ListPayments)

	// Phase 2: Multi-carrier SIMs, Expenses & Daily Ledger Summary
	protected.Get("/sims/inventory", simsH.ListInventory)
	protected.Post("/sims/inventory/batch", simsH.BatchRestock)
	protected.Delete("/sims/inventory/:client_id", simsH.SoftDeleteInventory)
	protected.Post("/sims/sales", simsH.CreateSale)
	protected.Get("/sims/sales", simsH.ListSales)
	protected.Delete("/sims/sales/:client_id", simsH.SoftDeleteSale)

	protected.Get("/expenses", expensesH.List)
	protected.Post("/expenses", expensesH.Upsert)
	protected.Delete("/expenses/:client_id", expensesH.SoftDelete)
	protected.Get("/ledger/summary", expensesH.Summary)

	// Phase 3: Encrypted Digital Cards Vault, Wallet Ledger, Subscriptions & ZainCash Init
	protected.Get("/cards", cardsH.List)
	protected.Post("/cards/purchase", cardsH.Purchase)
	protected.Get("/cards/sales", cardsH.ListSales)

	protected.Get("/wallet", walletH.Summary)

	protected.Get("/subscriptions/status", subsH.Status)
	protected.Post("/subscriptions/redeem", subsH.Redeem)
	protected.Post("/subscriptions/buy-with-wallet", subsH.BuyWithWallet)

	protected.Post("/payments/zaincash/init", zcH.Init)

	// Phase 4: 7-Tab Executive Admin API (strictly admin / superadmin)
	adm := protected.Group("/admin", middleware.RequireAdmin())
	adm.Get("/stats", adminH.Stats)

	adm.Get("/users", adminH.ListUsers)
	adm.Get("/users/export", adminH.ExportUsersCSV)
	adm.Post("/users", adminH.CreateUser)
	adm.Put("/users/:id", adminH.UpdateUser)
	adm.Post("/users/:id/device-lock", adminH.ToggleDeviceLock)
	adm.Delete("/users/:id", adminH.SoftDeleteUser)

	adm.Get("/plans", adminH.ListPlans)
	adm.Put("/plans/:plan_key", adminH.UpdatePlan)
	adm.Get("/activation-codes", adminH.ListActivationCodes)
	adm.Post("/activation-codes", adminH.GenerateActivationCodes)

	adm.Get("/wallets", adminH.ListWallets)
	adm.Post("/wallets/:user_id/adjust", adminH.AdjustWallet)

	adm.Get("/cards", adminH.ListCards)
	adm.Post("/cards", adminH.CreateCard)
	adm.Delete("/cards/:id", adminH.SoftDeleteCard)
	adm.Post("/vouchers/upload", adminH.UploadVouchers)

	adm.Get("/tickets", adminH.ListTickets)
	adm.Put("/tickets/:id", adminH.ReplyTicket)
	adm.Get("/announcements", adminH.ListAnnouncements)
	adm.Post("/announcements", adminH.CreateAnnouncement)
	adm.Delete("/announcements/:id", adminH.SoftDeleteAnnouncement)

	adm.Get("/config", adminH.GetConfig)
	adm.Put("/config", adminH.UpdateConfig)
	adm.Post("/backups/run-nightly", adminH.RunNightlyBackup)
	adm.Get("/backups/r2", adminH.ListR2Backups)

	// Embedded Web Portal & strict host isolation (v.urukiq.com / console.urukiq.com / vapi.urukiq.com)
	registerPortalRoutes(app)

	return app
}
