package credential

import (
	"context"
	"fmt"
	"github.com/example/webauthn-verification-service/internal/platform"
	"sync"
)

type Repository interface {
	Save(context.Context, Credential) error
	Get(context.Context, string, string) (Credential, error)
	ListByUser(context.Context, string, string) ([]Credential, error)
	Update(context.Context, Credential) error
}
type MemoryRepository struct {
	mu     sync.RWMutex
	values map[string]Credential
	listed []Credential
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{values: map[string]Credential{}}
}
func (r *MemoryRepository) Save(_ context.Context, c Credential) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.values[c.ID]; ok {
		return platform.ErrConflict
	}
	r.values[c.ID] = c
	return nil
}
func (r *MemoryRepository) Get(_ context.Context, t, id string) (Credential, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.values[id]
	if !ok || c.TenantID != t {
		return Credential{}, fmt.Errorf("credential %s: %w", id, platform.ErrNotFound)
	}
	return c, nil
}
func (r *MemoryRepository) ListByUser(_ context.Context, t, u string) ([]Credential, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	r.listed = r.listed[:0]
	for _, c := range r.values {
		if c.TenantID == t && c.UserID == u {
			c.PublicKey = nil
			r.listed = append(r.listed, c)
		}
	}
	return r.listed, nil
}
func (r *MemoryRepository) Update(_ context.Context, c Credential) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.values[c.ID]; !ok {
		return platform.ErrNotFound
	}
	r.values[c.ID] = c
	return nil
}
