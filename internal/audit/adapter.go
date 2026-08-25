package audit

import "context"

type Sink interface {
	Record(context.Context, Event) Event
}
type Exporter interface {
	Export(context.Context, string) ([]Event, error)
}
