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
	size     int
	mu       sync.RWMutex
	chans    map[string]chan string
	handlers []handler
	sendMu   sync.RWMutex
	done     chan struct{}
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		mu:       sync.RWMutex{},
		chans:    make(map[string]chan string),
		handlers: make([]handler, 0),
		sendMu:   sync.RWMutex{},
		done:     make(chan struct{}),
	}
}

func (c *Conveyer) getOrCreate(chanID string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	channel, ok := c.chans[chanID]
	if !ok {
		channel = make(chan string, c.size)
		c.chans[chanID] = channel
	}

	return channel
}

func (c *Conveyer) get(chanID string) (chan string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, ok := c.chans[chanID]

	return channel, ok
}

func (c *Conveyer) addHandler(handlerFunc handler) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.handlers = append(c.handlers, handlerFunc)
}
