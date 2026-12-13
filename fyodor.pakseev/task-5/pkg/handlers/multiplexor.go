package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

const noMultiplexer = "no multiplexer"

var ErrNoInputs = errors.New("no input channels")

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if output == nil {
		return ErrNilChannel
	}

	if len(inputs) == 0 {
		return ErrNoInputs
	}

	for index, input := range inputs {
		if input == nil {
			return fmt.Errorf("input %d: %w", index, ErrNilChannel)
		}
	}

	var workers sync.WaitGroup

	for _, input := range inputs {
		workers.Add(1)

		go func() {
			defer workers.Done()

			forward(ctx, input, output)
		}()
	}

	workers.Wait()

	return nil
}

func forward(ctx context.Context, input chan string, output chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case data, ok := <-input:
			if !ok {
				return
			}

			if strings.Contains(data, noMultiplexer) {
				continue
			}

			if !send(ctx, output, data) {
				return
			}
		}
	}
}
