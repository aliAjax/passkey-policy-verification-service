package main

import (
	"context"
	"flag"
	"github.com/example/webauthn-verification-service/internal/assertion"
	"github.com/example/webauthn-verification-service/internal/audit"
	"github.com/example/webauthn-verification-service/internal/challenge"
	"github.com/example/webauthn-verification-service/internal/credential"
	"github.com/example/webauthn-verification-service/internal/httpapi"
	"github.com/example/webauthn-verification-service/internal/platform"
	"github.com/example/webauthn-verification-service/internal/registration"
	"github.com/example/webauthn-verification-service/internal/risk"
	"github.com/example/webauthn-verification-service/internal/rp"
	"github.com/example/webauthn-verification-service/internal/session"
	"github.com/example/webauthn-verification-service/internal/worker"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	configPath := flag.String("config", "configs/config.yaml", "config path")
	flag.Parse()
	_ = configPath
	cfg := platform.LoadConfig()
	log := platform.NewLogger(cfg.LogLevel)
	clock := platform.SystemClock{}
	rpRepo := rp.NewMemoryRepository()
	rpSvc := rp.NewService(rpRepo, clock)
	chRepo := challenge.NewMemoryRepository()
	chSvc := challenge.NewService(chRepo, clock, cfg.ChallengeTTL)
	crRepo := credential.NewMemoryRepository()
	regSvc := registration.NewService(rpSvc, chSvc, crRepo, clock)
	authSvc := assertion.NewService(chSvc, crRepo, clock)
	riskSvc := risk.NewService()
	sessionSvc := session.NewService(cfg.SessionTTL)
	auditSvc := audit.NewService(clock)
	srv := httpapi.NewServer(rpSvc, regSvc, authSvc, crRepo, riskSvc, sessionSvc, auditSvc, log)
	handler := httpapi.RequestID(httpapi.Auth(cfg.AuthToken, srv.Routes()))
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	go worker.NewGC(chRepo, log).Run(ctx)
	go func() {
		log.Info("server started", slog.String("addr", cfg.HTTPAddr))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server stopped", slog.Any("error", err))
			cancel()
		}
	}()
	<-ctx.Done()
	shutdown, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	if err := server.Shutdown(shutdown); err != nil {
		log.Error("shutdown failed", slog.Any("error", err))
	}
	log.Info("server stopped")
}
