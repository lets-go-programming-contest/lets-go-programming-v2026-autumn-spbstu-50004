package conveyer

import (
	"context"
)

func (c *Conveyer) RegisterDecorator(
	decoratorFunc func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	inputChan := c.getOrCreate(input)
	outputChan := c.getOrCreate(output)

	c.addHandler(func(ctx context.Context) error {
		return decoratorFunc(ctx, inputChan, outputChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	multiplexerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inputChans := make([]chan string, len(inputs))

	for i, inputID := range inputs {
		inputChans[i] = c.getOrCreate(inputID)
	}

	outputChan := c.getOrCreate(output)

	c.addHandler(func(ctx context.Context) error {
		return multiplexerFunc(ctx, inputChans, outputChan)
	})
}

func (c *Conveyer) RegisterSeparator(
	separatorFunc func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	inputChan := c.getOrCreate(input)
	outputChans := make([]chan string, len(outputs))

	for i, outputID := range outputs {
		outputChans[i] = c.getOrCreate(outputID)
	}

	c.addHandler(func(ctx context.Context) error {
		return separatorFunc(ctx, inputChan, outputChans)
	})
}
