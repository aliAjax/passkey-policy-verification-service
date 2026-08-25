package rp

import (
	"context"
	"fmt"
	"github.com/example/webauthn-verification-service/internal/platform"
	"sync"
)

type Repository interface {
	Save(context.Context, Config) error
	Get(context.Context, string, string) (Config, error)
	List(context.Context, string) ([]Config, error)
}
type MemoryRepository struct {
	mu     sync.RWMutex
	values map[string]Config
}

func NewMemoryRepository() *MemoryRepository { return &MemoryRepository{values: map[string]Config{}} }
func (r *MemoryRepository) Save(_ context.Context, c Config) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, old := range r.values {
		if old.TenantID == c.TenantID && old.RPID == c.RPID && old.ID != c.ID {
			return fmt.Errorf("rp %s: %w", c.RPID, platform.ErrConflict)
		}
	}
	r.values[c.ID] = c
	return nil
}
func (r *MemoryRepository) Get(_ context.Context, t, id string) (Config, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.values[id]
	if !ok || c.TenantID != t {
		return Config{}, fmt.Errorf("rp %s: %w", id, platform.ErrNotFound)
	}
	return c, nil
}
func (r *MemoryRepository) List(_ context.Context, t string) ([]Config, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []Config{}
	for _, c := range r.values {
		if c.TenantID == t {
			out = append(out, c)
		}
	}
	return out, nil
}
