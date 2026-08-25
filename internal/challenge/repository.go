package challenge

import (
	"context"
	"fmt"
	"github.com/example/webauthn-verification-service/internal/platform"
	"sync"
	"time"
)

type Repository interface {
	Save(context.Context, Challenge) error
	Consume(context.Context, string, Kind, string) (Challenge, error)
	DeleteExpired(context.Context) int
}
type MemoryRepository struct {
	mu     sync.Mutex
	values map[string]Challenge
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{values: map[string]Challenge{}}
}
func (r *MemoryRepository) Save(_ context.Context, c Challenge) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.values[c.Value] = c
	return nil
}
func (r *MemoryRepository) Consume(_ context.Context, value string, kind Kind, tenant string) (Challenge, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.values[value]
	if !ok {
		return Challenge{}, fmt.Errorf("challenge: %w", platform.ErrNotFound)
	}
	if c.Consumed || c.Kind != kind || c.TenantID != tenant {
		return Challenge{}, fmt.Errorf("challenge: %w", platform.ErrReplay)
	}
	if !time.Now().UTC().Before(c.ExpiresAt) {
		return Challenge{}, fmt.Errorf("challenge: %w", platform.ErrExpired)
	}
	c.Consumed = true
	r.values[value] = c
	return c, nil
}
func (r *MemoryRepository) DeleteExpired(_ context.Context) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	now := time.Now().UTC()
	for k, c := range r.values {
		if !now.Before(c.ExpiresAt) {
			delete(r.values, k)
			n++
		}
	}
	return n
}
