package assertion

type Metrics struct {
	Verified uint64
	Failed   uint64
}

func (m *Metrics) IncVerified() { m.Verified++ }
func (m *Metrics) IncFailed()   { m.Failed++ }
