package conveyer

import "context"

func (c *Conveyer) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if fn == nil || c.running {
		return
	}

	inCh := c.getOrCreateChannel(input)
	outCh := c.getOrCreateChannel(output)

	c.stages = append(c.stages, func(ctx context.Context) error {
		return fn(ctx, inCh, outCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if fn == nil || c.running {
		return
	}

	inChans := make([]chan string, len(inputs))

	for i, name := range inputs {
		inChans[i] = c.getOrCreateChannel(name)
	}

	outCh := c.getOrCreateChannel(output)

	c.stages = append(c.stages, func(ctx context.Context) error {
		return fn(ctx, inChans, outCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if fn == nil || c.running {
		return
	}

	inCh := c.getOrCreateChannel(input)

	outChans := make([]chan string, len(outputs))

	for i, name := range outputs {
		outChans[i] = c.getOrCreateChannel(name)
	}

	c.stages = append(c.stages, func(ctx context.Context) error {
		return fn(ctx, inCh, outChans)
	})
}
