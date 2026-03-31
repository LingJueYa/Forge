package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stripe/stripe-go/v81"

	"github.com/LingJueYa/forge/internal/anchor"
	"github.com/LingJueYa/forge/internal/engine"
	"github.com/LingJueYa/forge/internal/server"
	"github.com/LingJueYa/forge/internal/task"
)

// ————————————————————————————————————————
// 配置
// ————————————————————————————————————————

type config struct {
	Port           string
	DatabaseURL    string
	StripeKey      string
	BaseRPCURL     string
	AnchorKey      string
	AnchorContract string
	BaseChainID    int64
}

func mustLoadConfig() config {
	must := func(key string) string {
		v := os.Getenv(key)
		if v == "" {
			fmt.Fprintf(os.Stderr, "missing required env: %s\n", key)
			os.Exit(1)
		}
		return v
	}

	return config{
		Port:           envOr("PORT", "8080"),
		DatabaseURL:    must("DATABASE_URL"),
		StripeKey:      must("STRIPE_KEY"),
		BaseRPCURL:     must("BASE_RPC_URL"),
		AnchorKey:      must("ANCHOR_PRIVATE_KEY"),
		AnchorContract: must("ANCHOR_CONTRACT"),
		BaseChainID:    84532, // Base Sepolia
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// ————————————————————————————————————————
// 启动
// ————————————————————————————————————————

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg := mustLoadConfig()

	// 连接外部依赖

	ctx := context.Background()

	db, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("connect database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	stripe.Key = cfg.StripeKey

	anc, err := anchor.New(cfg.BaseRPCURL, cfg.AnchorKey, cfg.AnchorContract, cfg.BaseChainID)
	if err != nil {
		log.Error("connect anchor", "error", err)
		os.Exit(1)
	}
	defer anc.Close()

	// 组装

	eng := engine.New(task.NewStore(db), anc, log)
	srv := server.New(eng, log)

	httpSrv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: srv.Handler(),
	}

	// 崩溃恢复

	go eng.RecoverSettling(ctx)

	// 启动

	go func() {
		log.Info("server started", "port", cfg.Port)
		if err := httpSrv.ListenAndServe(); err != http.ErrServerClosed {
			log.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	// 优雅关闭

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	log.Info("shutting down")
	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown error", "error", err)
	}
}
