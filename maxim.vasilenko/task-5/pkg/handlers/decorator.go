package handlers

import (
	"context"
	"errors"
	"strings"
)

const (
	decoratorPrefix    = "decorated: "
	noDecoratorTrigger = "no decorator"
)

var ErrCantBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(
	ctx context.Context,
	input chan string,
	output chan string,
) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, noDecoratorTrigger) {
				return ErrCantBeDecorated
			}

			result := data
			if !strings.HasPrefix(data, decoratorPrefix) {
				result = decoratorPrefix + data
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- result:
			}
		}
	}
}
