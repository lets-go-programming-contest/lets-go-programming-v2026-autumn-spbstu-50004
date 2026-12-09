package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

const (
	prefixText         = "decorated: "
	forbiddenDecorator = "no decorator"
	forbiddenMux       = "no multiplexer"
)

var ErrCannotBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("prefix decorator context canceled: %w", ctx.Err())
		case val, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(val, forbiddenDecorator) {
				return ErrCannotBeDecorated
			}

			if !strings.HasPrefix(val, prefixText) {
				val = prefixText + val
			}

			select {
			case <-ctx.Done():
				return fmt.Errorf("prefix decorator context canceled on send: %w", ctx.Err())
			case output <- val:
			}
		}
	}
}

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
