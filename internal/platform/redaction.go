package platform

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

var sensitiveKeys = map[string]struct{}{
	"authorization": {}, "cookie": {}, "credential": {}, "public_key": {}, "signature": {}, "challenge": {}, "token": {},
}

func RedactFields(values map[string]any) map[string]any {
	out := make(map[string]any, len(values))
	for key, value := range values {
		lower := strings.ToLower(strings.TrimSpace(key))
		if _, sensitive := sensitiveKeys[lower]; sensitive {
			out[key] = "[REDACTED]"
			continue
		}
		out[key] = value
	}
	return out
}

func Digest(value string) string {
	h := sha256.Sum256([]byte(value))
	return hex.EncodeToString(h[:12])
}

func MaskAddress(value string) string {
	if value == "" {
		return ""
	}
	parts := strings.Split(value, ".")
	if len(parts) == 4 {
		return strings.Join([]string{parts[0], parts[1], "x", "x"}, ".")
	}
	return Digest(value)
}
