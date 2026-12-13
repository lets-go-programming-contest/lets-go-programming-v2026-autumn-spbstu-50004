package handlers

import "context"

func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	idx := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if len(outputs) == 0 {
				continue
			}

			targetChan := outputs[idx%len(outputs)]
			idx++

			select {
			case <-ctx.Done():
				return nil
			case targetChan <- data:
			}
		}
	}
}
