package handlers

import (
	"context"
	"errors"
	"strings"
)

const (
	prefixText      = "decorated: "
	skipDecorateTag = "no decorator"
)

var ErrCannotDecorate = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case msg, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(msg, skipDecorateTag) {
				return ErrCannotDecorate
			}

			if !strings.HasPrefix(msg, prefixText) {
				msg = prefixText + msg
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- msg:
			}
		}
	}
}
