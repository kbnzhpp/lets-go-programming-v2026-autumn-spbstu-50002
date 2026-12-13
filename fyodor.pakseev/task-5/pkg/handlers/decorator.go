package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const (
	decoratorPrefix = "decorated: "
	noDecorator     = "no decorator"
)

var (
	ErrCantBeDecorated = errors.New("can't be decorated")
	ErrNilChannel      = errors.New("nil channel")
)

func send(ctx context.Context, ch chan string, v string) bool {
	select {
	case ch <- v:
		return true
	case <-ctx.Done():
		return false
	}
}

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	if input == nil || output == nil {
		return ErrNilChannel
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, noDecorator) {
				return fmt.Errorf("%w: %q", ErrCantBeDecorated, data)
			}

			if !strings.HasPrefix(data, decoratorPrefix) {
				data = decoratorPrefix + data
			}

			if !send(ctx, output, data) {
				return nil
			}
		}
	}
}
