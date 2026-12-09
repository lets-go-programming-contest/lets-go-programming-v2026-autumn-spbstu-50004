package conveyer

import "context"

func (c *Conveyer) RegisterDecorator(fn DecoratorFn, input string, output string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inChan := c.getOrCreateChan(input)
	outChan := c.getOrCreateChan(output)

	c.runners = append(c.runners, func(ctx context.Context) error {
		return fn(ctx, inChan, outChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(fn MultiplexerFn, inputs []string, output string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inChans := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		inChans = append(inChans, c.getOrCreateChan(name))
	}

	outChan := c.getOrCreateChan(output)

	c.runners = append(c.runners, func(ctx context.Context) error {
		return fn(ctx, inChans, outChan)
	})
}

func (c *Conveyer) RegisterSeparator(fn SeparatorFn, input string, outputs []string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inChan := c.getOrCreateChan(input)

	outChans := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outChans = append(outChans, c.getOrCreateChan(name))
	}

	c.runners = append(c.runners, func(ctx context.Context) error {
		return fn(ctx, inChan, outChans)
	})
}
