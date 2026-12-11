package handlers

import (
	"context"
	"errors"
	"strings"
)

const (
	prefixText         = "decorated: "
	forbiddenDecorator = "no decorator"
)

var ErrCannotBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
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
				return nil
			case output <- val:
			}
		}
	}
}
