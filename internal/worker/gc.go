package worker

import (
	"context"
	"github.com/example/webauthn-verification-service/internal/challenge"
	"log/slog"
	"time"
)

type GC struct {
	repo     challenge.Repository
	log      *slog.Logger
	interval time.Duration
}

func NewGC(repo challenge.Repository, log *slog.Logger) *GC {
	return &GC{repo: repo, log: log, interval: 30 * time.Second}
}
func (g *GC) Run(ctx context.Context) {
	t := time.NewTicker(g.interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			g.repo.DeleteExpired(ctx)
			return
		case <-t.C:
			g.log.Info("challenge gc", "deleted", g.repo.DeleteExpired(ctx))
		}
	}
}
