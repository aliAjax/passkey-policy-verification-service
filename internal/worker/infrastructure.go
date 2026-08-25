package worker

type Lease struct {
	Owner   string
	Expires int64
}

func (l Lease) Valid(now int64) bool { return now < l.Expires }
