package handlers

import (
	"context"
	"errors"
	"fmt"
)

var ErrNoOutputs = errors.New("no output channels")

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if input == nil {
		return ErrNilChannel
	}

	if len(outputs) == 0 {
		return ErrNoOutputs
	}

	for index, output := range outputs {
		if output == nil {
			return fmt.Errorf("output %d: %w", index, ErrNilChannel)
		}
	}

	for count := 0; ; count++ {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if !send(ctx, outputs[count%len(outputs)], data) {
				return nil
			}
		}
	}
}
