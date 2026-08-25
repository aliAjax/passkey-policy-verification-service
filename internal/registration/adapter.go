package registration

import "context"

type AttestationVerifier interface {
	Verify(context.Context, []byte) error
}
type Webhook interface {
	Notify(context.Context, string, map[string]any) error
}
