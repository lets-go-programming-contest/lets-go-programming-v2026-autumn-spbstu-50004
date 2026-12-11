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
		wg       sync.WaitGroup
		errOnce  sync.Once
		firstErr error
	)

	for _, h := range handlers {
		wg.Add(1)
		go func(h handler) {
			defer wg.Done()
			if err := h(ctx); err != nil {
				errOnce.Do(func() {
					firstErr = err
					cancel()
				})
			}
		}(h)
	}

	<-ctx.Done()

	cancel()
	wg.Wait()

	c.closeAll()

	return firstErr
}

func (c *Conveyer) closeAll() {
	close(c.done)

	c.sendMu.Lock()
	defer c.sendMu.Unlock()

	c.mu.Lock()
	defer c.mu.Unlock()

	for _, ch := range c.chans {
		close(ch)
	}
}
