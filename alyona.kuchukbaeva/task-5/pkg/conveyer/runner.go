package conveyer

import (
	"context"
	"fmt"
	"sync"
)

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()

		return ErrAlreadyRunning
	}

	c.running = true
	tasks := make([]stageTask, len(c.stages))
	copy(tasks, c.stages)
	c.mu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer c.closeAllChannels()

	var (
		wg       sync.WaitGroup
		errOnce  sync.Once
		firstErr error
	)

	for _, task := range tasks {
		wg.Add(1)

		go func(worker stageTask) {
			defer wg.Done()

			err := worker(runCtx)
			if err != nil {
				errOnce.Do(func() {
					firstErr = fmt.Errorf("stage execution failed: %w", err)

					cancel()
				})
			}
		}(task)
	}

	wg.Wait()

	return firstErr
}
