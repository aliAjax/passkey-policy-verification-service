package credential

import "context"

type CredentialLookup interface {
	Get(context.Context, string, string) (Credential, error)
	ListByUser(context.Context, string, string) ([]Credential, error)
}
type CredentialRevoker interface {
	Update(context.Context, Credential) error
}
