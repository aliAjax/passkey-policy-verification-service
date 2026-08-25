package challenge

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/example/webauthn-verification-service/internal/platform"
)

func TestChallengeConsumedOnce(t *testing.T) {
	clock := platform.FixedClock{Value: time.Now().UTC()}
	repo := NewMemoryRepository()
	svc := NewService(repo, clock, time.Minute)
	issued, err := svc.Issue(context.Background(), "tenant", "user", "example.test", Authentication)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Consume(context.Background(), issued.Value, Authentication, "tenant"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Consume(context.Background(), issued.Value, Authentication, "tenant"); !errors.Is(err, platform.ErrReplay) {
		t.Fatalf("expected replay error, got %v", err)
	}
}

func TestChallengeTenantIsolation(t *testing.T) {
	clock := platform.FixedClock{Value: time.Now().UTC()}
	repo := NewMemoryRepository()
	svc := NewService(repo, clock, time.Minute)
	issued, err := svc.Issue(context.Background(), "tenant-a", "user", "example.test", Registration)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Consume(context.Background(), issued.Value, Registration, "tenant-b"); !errors.Is(err, platform.ErrReplay) {
		t.Fatalf("expected replay error, got %v", err)
	}
}
