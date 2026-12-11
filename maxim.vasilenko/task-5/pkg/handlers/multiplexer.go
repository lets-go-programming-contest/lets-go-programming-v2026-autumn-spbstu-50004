package handlers

import (
	"context"
	"strings"
	"sync"
)

const noMultiplexerTrigger = "no multiplexer"

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	if len(inputs) == 0 {
		<-ctx.Done()

		return nil
	}

	var waitGroup sync.WaitGroup

	for _, inChan := range inputs {
		waitGroup.Add(1)

		go func(channel chan string) {
			defer waitGroup.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case data, ok := <-channel:
					if !ok {
						return
					}

					if strings.Contains(data, noMultiplexerTrigger) {
						continue
					}

					select {
					case <-ctx.Done():
						return
					case output <- data:
					}
				}
			}
		}(inChan)
	}

	waitGroup.Wait()

	return nil
}
