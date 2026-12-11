package conveyer

import (
	"context"
	"fmt"
	"sync"
)

func (c *Conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	c.mu.RLock()
	workers := make([]handlerFunc, len(c.workers))
	copy(workers, c.workers)
	c.mu.RUnlock()

	var (
		wg       sync.WaitGroup
		errOnce  sync.Once
		firstErr error
	)

	for _, worker := range workers {
		wg.Add(1)
		go func(w handlerFunc) {
			defer wg.Done()
			if err := w(runCtx); err != nil {
				errOnce.Do(func() {
					firstErr = fmt.Errorf("worker execution failed: %w", err)
					cancel()
				})
			}
		}(worker)
	}

	wg.Wait()
	cancel()
	c.closeAllChannels()

	return firstErr
}

func (c *Conveyer) Send(input string, data string) (err error) {
	c.mu.RLock()
	ch, exists := c.channels[input]
	c.mu.RUnlock()

	if !exists {
		return fmt.Errorf("%w: %s", ErrChanNotFound, input)
	}

	defer func() {
		if r := recover(); r != nil {
			err = ErrConveyerStopped
		}
	}()

	select {
	case <-c.doneCh:
		return ErrConveyerStopped
	case ch <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	ch, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("%w: %s", ErrChanNotFound, output)
	}

	val, ok := <-ch
	if !ok {
		return undefinedValue, nil
	}

	return val, nil
}
