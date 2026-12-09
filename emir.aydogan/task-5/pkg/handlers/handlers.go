package handlers

import (
	"context"
	"errors"
	"strings"
)

const (
	prefix             = "decorated: "
	decorationExcluded = "no decorator"
)

var errCannotDecorate = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		value, open := receive(ctx, input)
		if !open {
			return nil
		}

		if strings.Contains(value, decorationExcluded) {
			return errCannotDecorate
		}

		if !strings.HasPrefix(value, prefix) {
			value = prefix + value
		}

		if !forward(ctx, output, value) {
			return nil
		}
	}
}

func receive(ctx context.Context, input chan string) (string, bool) {
	select {
	case <-ctx.Done():
		return "", false
	case value, open := <-input:
		return value, open
	}
}

func forward(ctx context.Context, output chan string, value string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- value:
		return true
	}
}
