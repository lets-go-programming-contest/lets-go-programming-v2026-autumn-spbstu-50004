package conveyer

import (
	"context"
	"errors"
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
		size:      size,
		mu:        sync.RWMutex{},
		channels:  make(map[string]chan string),
		runners:   nil,
		closeOnce: sync.Once{},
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
