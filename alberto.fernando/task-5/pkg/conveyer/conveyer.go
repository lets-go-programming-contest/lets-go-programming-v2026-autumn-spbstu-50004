package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefined = "undefined"

var (
	errChanNotFound = errors.New("chan not found")
	errChanClosed   = errors.New("chan closed")
)

type handler func(ctx context.Context) error

type Conveyer struct {
	size int

	mu       sync.RWMutex
	chans    map[string]chan string
	handlers []handler

	sendMu sync.RWMutex
	done   chan struct{}
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:  size,
		chans: make(map[string]chan string),
		done:  make(chan struct{}),
	}
}

func (c *Conveyer) getOrCreate(id string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	ch, ok := c.chans[id]
	if !ok {
		ch = make(chan string, c.size)
		c.chans[id] = ch
	}
	return ch
}

func (c *Conveyer) get(id string) (chan string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	ch, ok := c.chans[id]
	return ch, ok
}

func (c *Conveyer) addHandler(h handler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.handlers = append(c.handlers, h)
}
