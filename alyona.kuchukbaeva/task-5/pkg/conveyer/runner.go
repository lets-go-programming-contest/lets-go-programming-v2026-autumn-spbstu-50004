package conveyer

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"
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

	defer c.closeAllChannels()

	group, groupCtx := errgroup.WithContext(ctx)

	for _, task := range tasks {
		currentTask := task

		group.Go(func() error {
			return currentTask(groupCtx)
		})
	}

	err := group.Wait()

	if err != nil {
		return fmt.Errorf("stage execution failed: %w", err)
	}

	return nil
}
