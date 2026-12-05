package handlers

import (
	"context"
	"strings"
	"sync"
)

const skipMultiplexTag = "no multiplexer"

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		return nil
	}

	var wg sync.WaitGroup

	for _, inCh := range inputs {
		wg.Add(1)

		go func(src chan string) {
			defer wg.Done()

			readFromSource(ctx, src, output)
		}(inCh)
	}

	wg.Wait()

	return nil
}

func readFromSource(ctx context.Context, src <-chan string, dst chan<- string) {
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-src:
			if !ok {
				return
			}

			if strings.Contains(msg, skipMultiplexTag) {
				continue
			}

			select {
			case <-ctx.Done():
				return
			case dst <- msg:
			}
		}
	}
}
