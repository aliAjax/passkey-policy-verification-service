package worker

import (
	"context"
	"errors"
	"sync"
)

type Job func(context.Context) error

type Pool struct {
	Concurrency int
}

func (p Pool) Execute(ctx context.Context, jobs []Job) error {
	limit := p.Concurrency
	if limit < 1 {
		limit = 1
	}
	queue := make(chan Job)
	errs := make(chan error, len(jobs))
	var workers sync.WaitGroup
	workers.Add(limit)
	for i := 0; i < limit; i++ {
		go func() {
			defer workers.Done()
			for job := range queue {
				if err := job(ctx); err != nil {
					errs <- err
				}
			}
		}()
	}

	go func() {
		defer close(queue)
		for _, job := range jobs {
			select {
			case <-ctx.Done():
				return
			case queue <- job:
			}
		}
	}()

	workers.Wait()
	close(errs)
	collected := make([]error, 0, len(errs)+1)
	for err := range errs {
		collected = append(collected, err)
	}
	if err := ctx.Err(); err != nil {
		collected = append(collected, err)
	}
	return errors.Join(collected...)
}
