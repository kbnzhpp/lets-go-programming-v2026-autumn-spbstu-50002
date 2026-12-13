package main

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/kbnzhpp/task-5/pkg/conveyer"
	"github.com/kbnzhpp/task-5/pkg/handlers"
)

const (
	bufferSize      = 8
	shutDownTimeout = 2 * time.Second
)

func main() {
	pipeline := conveyer.New(bufferSize)

	branches := []string{"left", "right"}

	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "decorated")
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "decorated", branches)
	pipeline.RegisterMultiplexer(handlers.MultiplexerFunc, branches, "out")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	runResult := make(chan error, 1)

	go func() {
		runResult <- pipeline.Run(ctx)
	}()

	messages := []string{"first", "second", "no multiplexer", "third"}

	for _, message := range messages {
		if err := pipeline.Send("in", message); err != nil {
			log.Panicf("send: %v", err)
		}
	}

	for range len(messages) - 1 {
		value, err := pipeline.Recv("out")
		if err != nil {
			log.Panicf("recv: %v", err)
		}

		log.Print(value)
	}

	if _, err := pipeline.Recv("unknown"); !errors.Is(err, conveyer.ErrChanNotFound) {
		log.Panicf("expected ErrChanNotFound, got: %v", err)
	}

	cancel()

	select {
	case err := <-runResult:
		if err != nil {
			log.Panicf("run: %v", err)
		}
	case <-time.After(shutDownTimeout):
		log.Panic("pipeline did not stop in time")
	}
}
