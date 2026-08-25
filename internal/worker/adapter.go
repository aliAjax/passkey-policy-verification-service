package worker

import "context"

type Runnable interface{ Run(context.Context) }
type Supervisor struct{ workers []Runnable }

func (s *Supervisor) Add(w Runnable) { s.workers = append(s.workers, w) }
func (s *Supervisor) Run(ctx context.Context) {
	for _, w := range s.workers {
		go w.Run(ctx)
	}
}
