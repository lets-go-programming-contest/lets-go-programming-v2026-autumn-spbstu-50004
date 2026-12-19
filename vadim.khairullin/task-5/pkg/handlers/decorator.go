package handlers

import (
	"context"
	"errors"
	"strings"
)

const decPrefix = "decorated: "

var errCantBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, open := <-input:
			if !open {
				return nil
			}

			if strings.Contains(data, "no decorator") {
				return errCantBeDecorated
			}

			if !strings.HasPrefix(data, decPrefix) {
				data = decPrefix + data
			}
			select {
			case output <- data:
			case <-ctx.Done():
				return nil
			}
		}
	}
}
