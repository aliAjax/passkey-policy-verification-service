package session

import "context"

type Issuer interface {
	Issue(context.Context, string, string) (Token, error)
}
type Revoker interface {
	Revoke(context.Context, string) error
}
