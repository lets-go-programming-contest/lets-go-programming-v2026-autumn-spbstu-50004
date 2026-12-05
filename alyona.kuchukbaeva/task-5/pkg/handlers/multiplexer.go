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

	var waitGroup sync.WaitGroup

	for _, inCh := range inputs {
		waitGroup.Add(1)

		go func(src chan string) {
			defer waitGroup.Done()

			readFromSource(ctx, src, output)
		}(inCh)
	}

	waitGroup.Wait()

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
