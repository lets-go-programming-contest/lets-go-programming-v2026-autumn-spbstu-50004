package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefinedValue = "undefined"

var (
	ErrChanNotFound = errors.New("chan not found")
	ErrChanClosed   = errors.New("chan is closed")
)

type workerFunc func(ctx context.Context) error

type Conveyer struct {
	size     int
	mutex    sync.RWMutex
	channels map[string]chan string
	workers  []workerFunc
	done     chan struct{}
	sendWg   sync.WaitGroup
	closed   bool
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		size:     size,
		mutex:    sync.RWMutex{},
		channels: make(map[string]chan string),
		workers:  make([]workerFunc, 0),
		done:     make(chan struct{}),
		sendWg:   sync.WaitGroup{},
		closed:   false,
	}
}

func (conv *Conveyer) getOrCreateChannel(name string) chan string {
	if channel, exists := conv.channels[name]; exists {
		return channel
	}

	channel := make(chan string, conv.size)
	conv.channels[name] = channel

	return channel
}

func (conv *Conveyer) closeAllChannels() {
	conv.mutex.Lock()

	if conv.closed {
		conv.mutex.Unlock()

		return
	}

	conv.closed = true

	close(conv.done)
	conv.mutex.Unlock()

	conv.sendWg.Wait()

	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	for _, channel := range conv.channels {
		close(channel)
	}
}
