package conveyer

import (
	"context"
	"sync"
)

func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	c.mu.RLock()
	handlers := make([]handler, len(c.handlers))
	copy(handlers, c.handlers)
	c.mu.RUnlock()

	var (
		waitGroup sync.WaitGroup
		errOnce   sync.Once
		firstErr  error
	)

	for _, handlerFunc := range handlers {
		waitGroup.Add(1)

		go func(handlerFunc handler) {
			defer waitGroup.Done()

			if err := handlerFunc(ctx); err != nil {
				errOnce.Do(func() {
					firstErr = err

					cancel()
				})
			}
		}(handlerFunc)
	}

	<-ctx.Done()

	cancel()
	waitGroup.Wait()
	c.closeAll()

	return firstErr
}

func (c *Conveyer) closeAll() {
	close(c.done)

	c.sendMu.Lock()
	defer c.sendMu.Unlock()

	c.mu.Lock()
	defer c.mu.Unlock()

	for _, channel := range c.chans {
		close(channel)
	}
}
