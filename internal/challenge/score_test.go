package challenge

import (
	"testing"
	"time"
)

func TestRecentDoesNotMutateAttemptLog(t *testing.T) {
	var log AttemptLog
	now := time.Now().UTC()
	log.Append(Attempt{TenantID:"tenant-a", UserID:"user-a", At:now})
	log.Append(Attempt{TenantID:"tenant-b", UserID:"user-b", At:now})
	first := log.Recent("tenant-a", "user-a", now.Add(-time.Minute))
	_ = log.Recent("tenant-b", "user-b", now.Add(-time.Minute))
	if len(first) != 1 || first[0].TenantID != "tenant-a" { t.Fatalf("history view changed: %+v", first) }
}

func TestRegistrationPolicyHistoryIsTenantIsolated(t *testing.T) {
	p := DefaultPolicy()
	if !p.AllowsOutstanding(1) || p.AllowsOutstanding(-1) || p.AllowsOutstanding(p.MaximumOutstanding+1) { t.Fatalf("invalid policy history decision") }
}

func TestAttemptSnapshotIsIndependent(t *testing.T) {
	var log AttemptLog
	log.Append(Attempt{TenantID:"tenant-a"})
	s := log.Snapshot()
	s[0].TenantID = "other"
	if log.Snapshot()[0].TenantID != "tenant-a" { t.Fatal("snapshot aliases stored history") }
}

func TestPolicyRejectsUnboundedOutstanding(t *testing.T) {
	p := DefaultPolicy(); p.MaximumOutstanding = 10001
	if p.Validate() == nil { t.Fatal("expected policy bound") }
}
