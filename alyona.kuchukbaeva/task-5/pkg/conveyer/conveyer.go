package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefinedValue = "undefined"

var (
	ErrChanNotFound    = errors.New("chan not found")
	ErrConveyerStopped = errors.New("conveyer is stopped")
	ErrAlreadyRunning  = errors.New("conveyer is already running")
)

type stageTask func(ctx context.Context) error

type Conveyer struct {
	bufSize   int
	mu        sync.RWMutex
	sendGuard sync.RWMutex
	channels  map[string]chan string
	stages    []stageTask
	running   bool
	closedCh  chan struct{}
	closeOnce sync.Once
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		bufSize:   size,
		mu:        sync.RWMutex{},
		sendGuard: sync.RWMutex{},
		channels:  make(map[string]chan string),
		stages:    make([]stageTask, 0),
		running:   false,
		closedCh:  make(chan struct{}),
		closeOnce: sync.Once{},
	}
}

func (c *Conveyer) getChannel(name string) (chan string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, exists := c.channels[name]

	return channel, exists
}

func (c *Conveyer) getOrCreateChannel(name string) chan string {
	channel, exists := c.channels[name]
	if !exists {
		channel = make(chan string, c.bufSize)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) closeAllChannels() {
	c.closeOnce.Do(func() {
		close(c.closedCh)

		c.sendGuard.Lock()
		defer c.sendGuard.Unlock()

		c.mu.Lock()
		defer c.mu.Unlock()

		for _, channel := range c.channels {
			close(channel)
		}
	})
}
