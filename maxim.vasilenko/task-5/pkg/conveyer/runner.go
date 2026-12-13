package conveyer

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"
)

func (conv *Conveyer) Run(ctx context.Context) error {
	defer conv.closeAllChannels()

	conv.mutex.RLock()
	workers := make([]workerFunc, len(conv.workers))
	copy(workers, conv.workers)
	conv.mutex.RUnlock()

	if len(workers) == 0 {
		<-ctx.Done()

		return nil
	}

	group, groupCtx := errgroup.WithContext(ctx)

	for _, worker := range workers {
		currentWorker := worker

		group.Go(func() error {
			return currentWorker(groupCtx)
		})
	}

	if err := group.Wait(); err != nil {
		return fmt.Errorf("conveyer run failed: %w", err)
	}

	return nil
}
