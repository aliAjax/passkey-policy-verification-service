package risk

import (
	"sort"
	"time"
)

type Factor struct {
	Name   string `json:"name"`
	Weight int    `json:"weight"`
	Reason string `json:"reason"`
}

type Assessment struct {
	Score    int        `json:"score"`
	Decision string     `json:"decision"`
	Factors  []Factor   `json:"factors"`
	ReviewBy *time.Time `json:"review_by,omitempty"`
}

type Policy struct {
	ReviewThreshold int
	DenyThreshold   int
	ReviewTTL       time.Duration
}

func DefaultPolicy() Policy {
	return Policy{ReviewThreshold: 50, DenyThreshold: 90, ReviewTTL: 24 * time.Hour}
}

func (p Policy) Assess(factors []Factor, now time.Time) Assessment {
	score := 0
	copyFactors := append([]Factor(nil), factors...)
	sort.Slice(copyFactors, func(i, j int) bool { return copyFactors[i].Weight > copyFactors[j].Weight })
	for _, factor := range copyFactors {
		score += factor.Weight
	}
	if score > 100 {
		score = 100
	}
	result := Assessment{Score: score, Decision: "allow", Factors: copyFactors}
	if score >= p.DenyThreshold {
		result.Decision = "deny"
	} else if score >= p.ReviewThreshold {
		result.Decision = "review"
		reviewBy := now.Add(p.ReviewTTL)
		result.ReviewBy = &reviewBy
	}
	return result
}

func DefaultFactors(ipChanged, uaChanged, counterRollback, backupChanged bool) []Factor {
	result := make([]Factor, 0, 4)
	if ipChanged {
		result = append(result, Factor{Name: "ip_changed", Weight: 15, Reason: "network fingerprint changed"})
	}
	if uaChanged {
		result = append(result, Factor{Name: "ua_changed", Weight: 10, Reason: "client fingerprint changed"})
	}
	if counterRollback {
		result = append(result, Factor{Name: "counter_rollback", Weight: 70, Reason: "authenticator counter decreased"})
	}
	if backupChanged {
		result = append(result, Factor{Name: "backup_state_changed", Weight: 20, Reason: "credential backup state changed"})
	}
	return result
}
