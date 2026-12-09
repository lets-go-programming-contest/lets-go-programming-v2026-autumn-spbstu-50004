package conveyer

import (
	"context"
	"sync"
)

type Conveyer struct {
	mu       sync.Mutex
	size     int
	channels map[string]chan string
	workers  []func(context.Context) error
	started  bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		mu:       sync.Mutex{},
		size:     max(size, 0),
		channels: make(map[string]chan string),
		workers:  nil,
		started:  false,
	}
}
