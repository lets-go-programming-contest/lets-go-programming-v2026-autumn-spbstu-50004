package handlers

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

const forbiddenMux = "no multiplexer"

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		return nil
	}

	var waitGroup sync.WaitGroup

	waitGroup.Add(len(inputs))

	for _, inputChan := range inputs {
		go func(currentChan chan string) {
			defer waitGroup.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case val, ok := <-currentChan:
					if !ok {
						return
					}

					if strings.Contains(val, forbiddenMux) {
						continue
					}

					select {
					case <-ctx.Done():
						return
					case output <- val:
					}
				}
			}
		}(inputChan)
	}

	waitGroup.Wait()

	if ctx.Err() != nil {
		return fmt.Errorf("multiplexer context canceled: %w", ctx.Err())
	}

	return nil
}
