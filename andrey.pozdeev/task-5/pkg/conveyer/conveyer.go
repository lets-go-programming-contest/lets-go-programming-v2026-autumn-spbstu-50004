package conveyer

import (
	"context"
	"errors"
	"sync"
)

const (
	closedValue = "undefined"
	minBufSize  = 0
)

var (
	ErrChanNotFound = errors.New("chan not found")
	ErrClosed       = errors.New("conveyer is closed")
)

type runnerFn func(ctx context.Context) error

type Conveyer struct {
	bufSize   int
	rwMu      sync.RWMutex
	chans     map[string]chan string
	jobs      []runnerFn
	isClosed  bool
	closeOnce sync.Once
}

func New(size int) *Conveyer {
	if size < minBufSize {
		size = minBufSize
	}

	return &Conveyer{
		bufSize:   size,
		rwMu:      sync.RWMutex{},
		chans:     make(map[string]chan string),
		jobs:      make([]runnerFn, 0),
		isClosed:  false,
		closeOnce: sync.Once{},
	}
}

func (c *Conveyer) ensureChan(id string) chan string {
	ch, ok := c.chans[id]
	if !ok {
		ch = make(chan string, c.bufSize)
		c.chans[id] = ch
	}

	return ch
}

func (c *Conveyer) lookupChan(id string) (chan string, bool) {
	c.rwMu.RLock()
	defer c.rwMu.RUnlock()

	ch, ok := c.chans[id]

	return ch, ok
}

func (c *Conveyer) shutdownChannels() {
	c.closeOnce.Do(func() {
		c.rwMu.Lock()
		defer c.rwMu.Unlock()

		c.isClosed = true

		for _, ch := range c.chans {
			close(ch)
		}
	})
}

func (c *Conveyer) Send(input string, data string) error {
	c.rwMu.RLock()

	if c.isClosed {
		c.rwMu.RUnlock()

		return ErrClosed
	}

	ch, ok := c.chans[input]
	c.rwMu.RUnlock()

	if !ok {
		return ErrChanNotFound
	}

	ch <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	ch, ok := c.lookupChan(output)
	if !ok {
		return "", ErrChanNotFound
	}

	msg, open := <-ch
	if !open {
		return closedValue, nil
	}

	return msg, nil
}
