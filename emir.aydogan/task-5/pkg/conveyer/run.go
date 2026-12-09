package conveyer

import (
	"context"
	"errors"
	"sync"
)

var errAlreadyRun = errors.New("conveyer has already been started")

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()

		return errAlreadyRun
	}

	c.started = true
	c.mu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	firstError := make(chan error, 1)

	var workers sync.WaitGroup

	for _, worker := range c.workers {
		workers.Add(1)

		go func() {
			defer workers.Done()

			if err := worker(runCtx); err != nil {
				select {
				case firstError <- err:
					cancel()
				default:
				}
			}
		}()
	}

	<-runCtx.Done()

	c.mu.Lock()
	close(c.stopping)
	c.mu.Unlock()

	workers.Wait()
	c.sends.Wait()

	for _, channel := range c.channels {
		close(channel)
	}

	select {
	case err := <-firstError:
		return err
	default:
		return nil
	}
}
