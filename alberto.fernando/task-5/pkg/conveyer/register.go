package conveyer

import (
	"context"
)

func (c *Conveyer) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	in := c.getOrCreate(input)
	out := c.getOrCreate(output)

	c.addHandler(func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	ins := make([]chan string, len(inputs))
	for i, id := range inputs {
		ins[i] = c.getOrCreate(id)
	}
	out := c.getOrCreate(output)

	c.addHandler(func(ctx context.Context) error {
		return fn(ctx, ins, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	in := c.getOrCreate(input)
	outs := make([]chan string, len(outputs))
	for i, id := range outputs {
		outs[i] = c.getOrCreate(id)
	}

	c.addHandler(func(ctx context.Context) error {
		return fn(ctx, in, outs)
	})
}
