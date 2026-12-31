package server

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"

	"venus_backend/internal/auth"
	"venus_backend/internal/config"
	"venus_backend/internal/debts"
	"venus_backend/internal/expenses"
	"venus_backend/internal/middleware"
	"venus_backend/internal/sims"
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

	// Health check verifying real PostgreSQL connectivity.
	app.Get("/healthz", func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.Context(), 3*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			return middleware.Fail(c, fiber.StatusServiceUnavailable, "db_unavailable", "قاعدة البيانات غير متاحة")
		}
		return middleware.OK(c, fiber.Map{"status": "ok"})
	})

	authH := &auth.Handler{
		Pool:      pool,
		JWTSecret: cfg.JWTSecret,
		JWTTTL:    cfg.JWTTTL,
	}
	debtsH := &debts.Handler{Pool: pool}
	simsH := &sims.Handler{Pool: pool}
	expensesH := &expenses.Handler{Pool: pool}

	v2 := app.Group("/api/v2")
	v2.Post("/auth/register", authH.Register)
	v2.Post("/auth/login", authH.Login)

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

	return app
}
