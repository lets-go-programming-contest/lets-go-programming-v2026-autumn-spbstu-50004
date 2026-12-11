package handlers

import (
	"context"
	"strings"
	"sync"
)

const noMultiplexSubstr = "no multiplexer"

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	var wg sync.WaitGroup

	for _, inCh := range inputs {
		wg.Add(1)
		go func(ch <-chan string) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case data, ok := <-ch:
					if !ok {
						return
					}
					if strings.Contains(data, noMultiplexSubstr) {
						continue
					}
					select {
					case <-ctx.Done():
						return
					case output <- data:
					}
				}
			}
		}(inCh)
	}

	wg.Wait()

	return nil
}
