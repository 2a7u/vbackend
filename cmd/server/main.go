package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"venus_backend/internal/backups"
	"venus_backend/internal/config"
	"venus_backend/internal/db"
	"venus_backend/internal/server"
)

func main() {
	loc, err := time.LoadLocation("Asia/Baghdad")
	if err == nil {
		time.Local = loc
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connect failed: %v", err)
	}
	defer pool.Close()

	if err := db.InitSchema(ctx, pool); err != nil {
		log.Fatalf("schema init failed: %v", err)
	}
	log.Println("VENUS v2-clean canonical schema verified (zero auto-reset)")

	backupSvc := backups.NewService(pool, cfg.BackupWorkerURL, cfg.BackupIngestToken)
	backupSvc.StartScheduler(ctx)

	app := server.New(pool, cfg)

	go func() {
		log.Printf("VENUS POS v2-clean listening on :%s", cfg.Port)
		if err := app.Listen(":" + cfg.Port); err != nil {
			log.Fatalf("server listen failed: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
	log.Println("server stopped cleanly")
}
