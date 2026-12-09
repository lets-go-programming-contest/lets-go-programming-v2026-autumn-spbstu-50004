package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const UndefinedValue = "undefined"

var ErrChanNotFound = errors.New("chan not found")

type (
	DecoratorFn   func(ctx context.Context, input chan string, output chan string) error
	MultiplexerFn func(ctx context.Context, inputs []chan string, output chan string) error
	SeparatorFn   func(ctx context.Context, input chan string, outputs []chan string) error
)

type Conveyer struct {
	size      int
	mu        sync.RWMutex
	channels  map[string]chan string
	runners   []func(ctx context.Context) error
	closeOnce sync.Once
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
	}
}

func (c *Conveyer) getOrCreateChan(name string) chan string {
	if channel, exists := c.channels[name]; exists {
		return channel
	}

	channel := make(chan string, c.size)
	c.channels[name] = channel

	return channel
}

func (c *Conveyer) closeAllChannels() {
	c.closeOnce.Do(func() {
		c.mu.Lock()
		defer c.mu.Unlock()

		for _, channel := range c.channels {
			close(channel)
		}
	})
}

func (c *Conveyer) RegisterDecorator(fn DecoratorFn, input string, output string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inChan := c.getOrCreateChan(input)
	outChan := c.getOrCreateChan(output)

	c.runners = append(c.runners, func(ctx context.Context) error {
		return fn(ctx, inChan, outChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(fn MultiplexerFn, inputs []string, output string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inChans := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		inChans = append(inChans, c.getOrCreateChan(name))
	}

	outChan := c.getOrCreateChan(output)

	c.runners = append(c.runners, func(ctx context.Context) error {
		return fn(ctx, inChans, outChan)
	})
}

func (c *Conveyer) RegisterSeparator(fn SeparatorFn, input string, outputs []string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inChan := c.getOrCreateChan(input)

	outChans := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outChans = append(outChans, c.getOrCreateChan(name))
	}

	c.runners = append(c.runners, func(ctx context.Context) error {
		return fn(ctx, inChan, outChans)
	})
}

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

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	channel, exists := c.channels[input]
	c.mu.RUnlock()

	if !exists {
		return fmt.Errorf("%w: %s", ErrChanNotFound, input)
	}

	channel <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("%w: %s", ErrChanNotFound, output)
	}

	val, ok := <-channel
	if !ok {
		return UndefinedValue, nil
	}

	return val, nil
}
