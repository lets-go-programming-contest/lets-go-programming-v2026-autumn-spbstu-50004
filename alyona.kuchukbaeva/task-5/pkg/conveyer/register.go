package conveyer

import "context"

func (c *Conveyer) RegisterDecorator(
	handler func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if handler == nil || c.running {
		return
	}

	inCh := c.getOrCreateChannel(input)
	outCh := c.getOrCreateChannel(output)

	c.stages = append(c.stages, func(ctx context.Context) error {
		return handler(ctx, inCh, outCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if handler == nil || c.running {
		return
	}

	inChans := make([]chan string, len(inputs))

	for i, name := range inputs {
		inChans[i] = c.getOrCreateChannel(name)
	}

	outCh := c.getOrCreateChannel(output)

	c.stages = append(c.stages, func(ctx context.Context) error {
		return handler(ctx, inChans, outCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if handler == nil || c.running {
		return
	}

	inCh := c.getOrCreateChannel(input)

	outChans := make([]chan string, len(outputs))

	for i, name := range outputs {
		outChans[i] = c.getOrCreateChannel(name)
	}

	c.stages = append(c.stages, func(ctx context.Context) error {
		return handler(ctx, inCh, outChans)
	})
}
