package worker

type Lease struct {
	Owner   string
	Expires int64
	Done    <-chan struct{}
}

func (l Lease) Valid(now int64) bool { return now < l.Expires }
