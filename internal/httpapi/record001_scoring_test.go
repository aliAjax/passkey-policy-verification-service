package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/example/webauthn-verification-service/internal/assertion"
	"github.com/example/webauthn-verification-service/internal/audit"
	"github.com/example/webauthn-verification-service/internal/challenge"
	"github.com/example/webauthn-verification-service/internal/credential"
	"github.com/example/webauthn-verification-service/internal/platform"
	"github.com/example/webauthn-verification-service/internal/registration"
	"github.com/example/webauthn-verification-service/internal/risk"
	"github.com/example/webauthn-verification-service/internal/rp"
	"github.com/example/webauthn-verification-service/internal/session"
)

func record001Server(repo *credential.MemoryRepository) *Server {
	clock := platform.FixedClock{Value: time.Unix(1_700_000_000, 0)}
	rpSvc := rp.NewService(rp.NewMemoryRepository(), clock)
	chSvc := challenge.NewService(challenge.NewMemoryRepository(), clock, time.Minute)
	return NewServer(rpSvc, registration.NewService(rpSvc, chSvc, repo, clock), assertion.NewService(chSvc, repo, clock), repo, risk.NewService(), session.NewService(time.Minute), audit.NewService(clock), slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func record001Seed(t *testing.T, repo *credential.MemoryRepository, tenant, user, id string) {
	t.Helper()
	if err := repo.Save(context.Background(), credential.Credential{ID: id, TenantID: tenant, UserID: user, DeviceName: id}); err != nil {
		t.Fatal(err)
	}
}

func TestCredentialListSnapshotSurvivesNextQuery(t *testing.T) {
	repo := credential.NewMemoryRepository()
	record001Seed(t, repo, "tenant-a", "user-a", "a-key")
	record001Seed(t, repo, "tenant-b", "user-b", "b-key")
	first, _ := repo.ListByUser(context.Background(), "tenant-a", "user-a")
	_, _ = repo.ListByUser(context.Background(), "tenant-b", "user-b")
	if len(first) != 1 || first[0].ID != "a-key" {
		t.Fatalf("first snapshot changed after another query: %+v", first)
	}
}

func TestCredentialListsRemainTenantIsolatedUnderConcurrency(t *testing.T) {
	repo := credential.NewMemoryRepository()
	record001Seed(t, repo, "tenant-a", "user-a", "a-key")
	record001Seed(t, repo, "tenant-b", "user-b", "b-key")
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); <-start; _, _ = repo.ListByUser(context.Background(), "tenant-a", "user-a") }()
		go func() { defer wg.Done(); <-start; _, _ = repo.ListByUser(context.Background(), "tenant-b", "user-b") }()
	}
	close(start)
	wg.Wait()
}

func TestCredentialListConcurrentRevokeUsesStableSnapshot(t *testing.T) {
	repo := credential.NewMemoryRepository()
	record001Seed(t, repo, "tenant-a", "user-a", "a-key")
	snapshot, _ := repo.ListByUser(context.Background(), "tenant-a", "user-a")
	c, _ := repo.Get(context.Background(), "tenant-a", "a-key")
	c.Revoked = true
	if err := repo.Update(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	_, _ = repo.ListByUser(context.Background(), "tenant-a", "user-a")
	if len(snapshot) != 1 || snapshot[0].Revoked {
		t.Fatalf("revoke changed an earlier list snapshot: %+v", snapshot)
	}
}

func TestCredentialHTTPResponsesDoNotShareMutableView(t *testing.T) {
	repo := credential.NewMemoryRepository()
	record001Seed(t, repo, "tenant-a", "user-a", "a-key")
	record001Seed(t, repo, "tenant-b", "user-b", "b-key")
	server := record001Server(repo).Routes()
	start := make(chan struct{})
	var wg sync.WaitGroup
	for _, path := range []string{"/v1/users/tenant-a/user-a", "/v1/users/tenant-b/user-b"} {
		path := path
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < 200; i++ {
				rec := httptest.NewRecorder()
				req := httptest.NewRequest(http.MethodGet, path, nil)
				server.ServeHTTP(rec, req)
				var body struct {
					Items []credential.Credential `json:"items"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || len(body.Items) != 1 {
					t.Errorf("bad response for %s: %s", path, rec.Body.String())
				}
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 200; i++ {
			c, _ := repo.Get(context.Background(), "tenant-a", "a-key")
			c.Revoked = !c.Revoked
			_ = repo.Update(context.Background(), c)
		}
	}()
	close(start)
	wg.Wait()
}
