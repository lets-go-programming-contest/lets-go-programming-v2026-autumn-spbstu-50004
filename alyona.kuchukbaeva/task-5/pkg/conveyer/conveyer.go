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
		bufSize:  size,
		channels: make(map[string]chan string),
		stages:   make([]stageTask, 0),
		closedCh: make(chan struct{}),
	}
}

func (c *Conveyer) getChannel(name string) (chan string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	ch, exists := c.channels[name]

	return ch, exists
}

func (c *Conveyer) getOrCreateChannel(name string) chan string {
	ch, exists := c.channels[name]
	if !exists {
		ch = make(chan string, c.bufSize)
		c.channels[name] = ch
	}

	return ch
}

func (c *Conveyer) closeAllChannels() {
	c.closeOnce.Do(func() {
		close(c.closedCh)

		c.sendGuard.Lock()
		defer c.sendGuard.Unlock()

		c.mu.Lock()
		defer c.mu.Unlock()

		for _, ch := range c.channels {
			close(ch)
		}
	})
}
