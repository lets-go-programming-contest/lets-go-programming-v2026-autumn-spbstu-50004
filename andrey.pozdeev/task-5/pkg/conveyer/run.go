package conveyer

import (
	"context"
	"fmt"
	"sync"
)

func (c *Conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)

	defer c.shutdownChannels()
	defer cancel()

	c.rwMu.RLock()
	jobs := make([]runnerFn, len(c.jobs))
	copy(jobs, c.jobs)
	c.rwMu.RUnlock()

	var (
		wg       sync.WaitGroup
		onceErr  sync.Once
		firstErr error
	)

	for _, job := range jobs {
		wg.Add(1)

		go func(fn runnerFn) {
			defer wg.Done()

			if err := fn(runCtx); err != nil {
				onceErr.Do(func() {
					firstErr = fmt.Errorf("handler execution failed: %w", err)

					cancel()
				})
			}
		}(job)
	}

	wg.Wait()

	return firstErr
}
