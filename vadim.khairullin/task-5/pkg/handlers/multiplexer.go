package handlers

import (
	"context"
	"strings"
	"sync"
)

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var waitGroup sync.WaitGroup

	for _, inp := range inputs {
		waitGroup.Add(1)

		toOutput := func(inp chan string) {
			defer waitGroup.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case data, open := <-inp:
					if !open {
						return
					}

					if strings.Contains(data, "no multiplexer") {
						continue
					}
					select {
					case output <- data:
					case <-ctx.Done():
						return
					}
				}
			}
		}
		go toOutput(inp)
	}

	waitGroup.Wait()

	return nil
}
