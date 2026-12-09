package conveyer

import (
	"context"
	"fmt"
	"sync"
)

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.RLock()
	runnersSnapshot := make([]func(ctx context.Context) error, len(c.runners))
	copy(runnersSnapshot, c.runners)
	c.mu.RUnlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errChan := make(chan error, len(runnersSnapshot))

	var waitGroup sync.WaitGroup

	waitGroup.Add(len(runnersSnapshot))

	for _, runner := range runnersSnapshot {
		go func(task func(ctx context.Context) error) {
			defer waitGroup.Done()

			if err := task(runCtx); err != nil {
				select {
				case errChan <- err:
				default:
				}

				cancel()
			}
		}(runner)
	}

	waitGroup.Wait()
	c.closeAllChannels()

	select {
	case err := <-errChan:
		return err
	default:
		if ctx.Err() != nil {
			return fmt.Errorf("conveyer stopped by context: %w", ctx.Err())
		}

		return nil
	}
}
