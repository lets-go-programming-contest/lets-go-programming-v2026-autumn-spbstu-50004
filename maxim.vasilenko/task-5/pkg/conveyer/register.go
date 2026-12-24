package conveyer

import "context"

func (conv *Conveyer) RegisterDecorator(
	handler func(
		ctx context.Context,
		input chan string,
		output chan string,
	) error,
	input string,
	output string,
) {
	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	inChan := conv.getOrCreateChannel(input)
	outChan := conv.getOrCreateChannel(output)

	conv.workers = append(conv.workers, func(ctx context.Context) error {
		return handler(ctx, inChan, outChan)
	})
}

func (conv *Conveyer) RegisterMultiplexer(
	handler func(
		ctx context.Context,
		inputs []chan string,
		output chan string,
	) error,
	inputs []string,
	output string,
) {
	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	inChans := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		inChans = append(inChans, conv.getOrCreateChannel(name))
	}

	outChan := conv.getOrCreateChannel(output)

	conv.workers = append(conv.workers, func(ctx context.Context) error {
		return handler(ctx, inChans, outChan)
	})
}

func (conv *Conveyer) RegisterSeparator(
	handler func(
		ctx context.Context,
		input chan string,
		outputs []chan string,
	) error,
	input string,
	outputs []string,
) {
	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	inChan := conv.getOrCreateChannel(input)
	outChans := make([]chan string, 0, len(outputs))

	for _, name := range outputs {
		outChans = append(outChans, conv.getOrCreateChannel(name))
	}

	conv.workers = append(conv.workers, func(ctx context.Context) error {
		return handler(ctx, inChan, outChans)
	})
}
