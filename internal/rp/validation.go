package rp

import (
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/example/webauthn-verification-service/internal/platform"
)

type ValidationIssue struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func ValidateConfig(c Config) []ValidationIssue {
	issues := make([]ValidationIssue, 0)
	if strings.TrimSpace(c.TenantID) == "" {
		issues = append(issues, ValidationIssue{Field: "tenant_id", Code: "required", Message: "tenant_id is required"})
	}
	if strings.TrimSpace(c.RPID) == "" {
		issues = append(issues, ValidationIssue{Field: "rp_id", Code: "required", Message: "rp_id is required"})
	}
	if strings.ContainsAny(c.RPID, "/: ") {
		issues = append(issues, ValidationIssue{Field: "rp_id", Code: "hostname", Message: "rp_id must be a hostname"})
	}
	if len(c.Origins) == 0 {
		issues = append(issues, ValidationIssue{Field: "origins", Code: "required", Message: "at least one origin is required"})
	}
	seen := map[string]struct{}{}
	for i, origin := range c.Origins {
		u, err := url.Parse(origin)
		if err != nil || u.Host == "" || (u.Scheme != "https" && origin != "http://localhost") {
			issues = append(issues, ValidationIssue{Field: fmt.Sprintf("origins[%d]", i), Code: "invalid_origin", Message: "origin must be https or localhost"})
			continue
		}
		if _, ok := seen[origin]; ok {
			issues = append(issues, ValidationIssue{Field: fmt.Sprintf("origins[%d]", i), Code: "duplicate", Message: "origin is duplicated"})
		}
		seen[origin] = struct{}{}
	}
	sort.Slice(issues, func(i, j int) bool { return issues[i].Field < issues[j].Field })
	return issues
}

func EnsureValid(c Config) error {
	issues := ValidateConfig(c)
	if len(issues) == 0 {
		return nil
	}
	return fmt.Errorf("%s: %w", issues[0].Message, platform.ErrInvalid)
}
