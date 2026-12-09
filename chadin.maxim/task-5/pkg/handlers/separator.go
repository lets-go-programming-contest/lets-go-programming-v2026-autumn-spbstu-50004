package handlers

import (
	"context"
	"fmt"
)

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return nil
	}

	index := 0

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("separator context canceled: %w", ctx.Err())
		case val, ok := <-input:
			if !ok {
				return nil
			}

			targetChan := outputs[index%len(outputs)]
			index++

			select {
			case <-ctx.Done():
				return fmt.Errorf("separator context canceled on send: %w", ctx.Err())
			case targetChan <- val:
			}
		}
	}
}
