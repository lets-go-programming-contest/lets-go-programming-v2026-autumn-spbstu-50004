package handlers

import "context"

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return nil
	}

	next := 0

	for {
		value, open := receive(ctx, input)
		if !open || !forward(ctx, outputs[next], value) {
			return nil
		}

		next = (next + 1) % len(outputs)
	}
}
