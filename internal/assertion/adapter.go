package assertion

import "context"

type CounterPolicy interface {
	Accept(context.Context, uint32, uint32) bool
}
type DefaultCounterPolicy struct{}

func (DefaultCounterPolicy) Accept(_ context.Context, old, next uint32) bool { return next >= old }
