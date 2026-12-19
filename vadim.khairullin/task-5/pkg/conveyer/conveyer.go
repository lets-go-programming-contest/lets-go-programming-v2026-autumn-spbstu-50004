package conveyer

import (
	"context"
	"errors"
	"sync"
)

var errChanNotFound = errors.New("chan not found")

const undefined = "undefined"

type handler func(ctx context.Context) error

type Conveyer struct {
	size     int
	mutex    sync.RWMutex
	channels map[string]chan string
	handlers []handler
}

func (c *Conveyer) getOrCreateChan(name string) chan string {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	channel, open := c.channels[name]
	if !open {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		mutex:    sync.RWMutex{},
		channels: make(map[string]chan string),
		handlers: nil,
	}
}

func (c *Conveyer) RegisterDecorator(
	function func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	inp := c.getOrCreateChan(input)

	out := c.getOrCreateChan(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return function(ctx, inp, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	function func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	inp := c.getOrCreateChan(input)
	outs := make([]chan string, 0, len(outputs))

	for _, name := range outputs {
		outs = append(outs, c.getOrCreateChan(name))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return function(ctx, inp, outs)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	function func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	ins := make([]chan string, 0, len(inputs))

	for _, name := range inputs {
		ins = append(ins, c.getOrCreateChan(name))
	}

	out := c.getOrCreateChan(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return function(ctx, ins, out)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		waitGroup sync.WaitGroup
		once      sync.Once
		errResult error
	)

	for _, hand := range c.handlers {
		waitGroup.Add(1)

		errorCheck := func(h handler) {
			defer waitGroup.Done()

			if err := h(ctx); err != nil {
				once.Do(func() {
					errResult = err

					cancel()
				})
			}
		}
		go errorCheck(hand)
	}

	waitGroup.Wait()
	c.mutex.Lock()

	for _, channel := range c.channels {
		close(channel)
	}
	c.mutex.Unlock()

	return errResult
}

func (c *Conveyer) Send(input string, data string) error {
	c.mutex.RLock()

	channel, open := c.channels[input]
	c.mutex.RUnlock()

	if !open {
		return errChanNotFound
	}

	channel <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mutex.RLock()
	channel, open := c.channels[output]
	c.mutex.RUnlock()

	if !open {
		return "", errChanNotFound
	}

	data, open := <-channel
	if !open {
		return undefined, nil
	}

	return data, nil
}
