package rp

import (
	"context"
	"fmt"
	"sync"

	"github.com/example/webauthn-verification-service/internal/platform"
)

type Version struct {
	ID        string   `json:"id"`
	ConfigID  string   `json:"config_id"`
	Number    int64    `json:"number"`
	Origins   []string `json:"origins"`
	Published bool     `json:"published"`
}

type VersionStore struct {
	mu     sync.RWMutex
	values map[string][]Version
}

func NewVersionStore() *VersionStore { return &VersionStore{values: map[string][]Version{}} }

func (s *VersionStore) Create(_ context.Context, configID string, origins []string) (Version, error) {
	if configID == "" || len(origins) == 0 {
		return Version{}, platform.ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	next := int64(len(s.values[configID]) + 1)
	v := Version{ID: platform.NewID("rpv"), ConfigID: configID, Number: next, Origins: append([]string(nil), origins...)}
	s.values[configID] = append(s.values[configID], v)
	return v, nil
}

func (s *VersionStore) Publish(_ context.Context, configID string, number int64) (Version, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	versions := s.values[configID]
	for i := range versions {
		versions[i].Published = versions[i].Number == number
		if versions[i].Published {
			s.values[configID] = versions
			return versions[i], nil
		}
	}
	return Version{}, fmt.Errorf("version %d: %w", number, platform.ErrNotFound)
}

func (s *VersionStore) List(_ context.Context, configID string) []Version {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]Version(nil), s.values[configID]...)
}
