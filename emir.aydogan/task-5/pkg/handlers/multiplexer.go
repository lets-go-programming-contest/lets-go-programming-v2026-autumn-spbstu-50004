package handlers

import (
	"context"
	"reflect"
	"strings"
)

const (
	multiplexExcluded = "no multiplexer"
	cancelCase        = 0
)

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	cases := []reflect.SelectCase{{
		Dir:  reflect.SelectRecv,
		Chan: reflect.ValueOf(ctx.Done()),
		Send: reflect.Value{},
	}}

	for _, input := range inputs {
		if input != nil {
			cases = append(cases, reflect.SelectCase{
				Dir:  reflect.SelectRecv,
				Chan: reflect.ValueOf(input),
				Send: reflect.Value{},
			})
		}
	}

	for len(cases) > 1 {
		index, value, open := reflect.Select(cases)

		switch {
		case index == cancelCase:
			return nil
		case !open:
			last := len(cases) - 1
			cases[index] = cases[last]
			cases = cases[:last]
		default:
			data := value.String()
			if !strings.Contains(data, multiplexExcluded) && !forward(ctx, output, data) {
				return nil
			}
		}
	}

	return nil
}
