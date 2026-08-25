package registration

import "context"

type NoopAttestation struct{}

func (NoopAttestation) Verify(_ context.Context, _ []byte) error { return nil }
