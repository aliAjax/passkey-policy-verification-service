package audit

import (
	"sort"
	"strings"
	"time"
)

type Filter struct {
	TenantID string
	UserID   string
	Kinds    []string
	Success  *bool
	After    time.Time
	Before   time.Time
	Limit    int
}

func Match(e Event, f Filter) bool {
	if f.TenantID != "" && e.TenantID != f.TenantID {
		return false
	}
	if f.UserID != "" && e.UserID != f.UserID {
		return false
	}
	if !f.After.IsZero() && e.CreatedAt.Before(f.After) {
		return false
	}
	if !f.Before.IsZero() && !e.CreatedAt.Before(f.Before) {
		return false
	}
	if f.Success != nil && e.Success != *f.Success {
		return false
	}
	if len(f.Kinds) > 0 {
		found := false
		for _, kind := range f.Kinds {
			if strings.EqualFold(kind, e.Kind) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func ApplyFilter(events []Event, f Filter) []Event {
	out := make([]Event, 0)
	for _, e := range events {
		if Match(e, f) {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if f.Limit > 0 && len(out) > f.Limit {
		out = out[:f.Limit]
	}
	return out
}
