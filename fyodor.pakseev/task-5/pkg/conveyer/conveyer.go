package conveyer

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
)

const undefined = "undefined"

var (
	ErrChanNotFound = errors.New("chan not found")
	ErrStopped      = errors.New("conveyer stopped")
	ErrAlreadyRun   = errors.New("conveyer already started")
)

type conveyer interface {
	RegisterDecorator(
		fn func(ctx context.Context, input chan string, output chan string) error,
		input string,
		output string,
	)
	RegisterMultiplexer(
		fn func(ctx context.Context, inputs []chan string, output chan string) error,
		inputs []string,
		output string,
	)
	RegisterSeparator(
		fn func(ctx context.Context, input chan string, outputs []chan string) error,
		input string,
		outputs []string,
	)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type Conveyer struct {
	size     int
	mu       sync.RWMutex
	channels map[string]chan string
	handlers []func(ctx context.Context) error
	closed   map[string]bool
	started  atomic.Bool
	stopping chan struct{}
}

func New(size int) *Conveyer {
	pipeline := new(Conveyer)
	pipeline.size = size
	pipeline.mu = sync.RWMutex{}
	pipeline.channels = make(map[string]chan string)
	pipeline.stopping = make(chan struct{})

	return pipeline
}

func (c *Conveyer) channel(id string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	channel, ok := c.channels[id]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[id] = channel
	}

	return channel
}

func (c *Conveyer) channelList(names []string) []chan string {
	channels := make([]chan string, len(names))
	for i, name := range names {
		channels[i] = c.channel(name)
	}

	return channels
}

func (c *Conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input, output string,
) {
	in, out := c.channel(input), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	in, outs := c.channel(input), c.channelList(outputs)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, in, outs)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	ins, out := c.channelList(inputs), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, ins, out)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	if !c.started.CompareAndSwap(false, true) {
		return ErrAlreadyRun
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	c.mu.RLock()
	handlers := slices.Clone(c.handlers)
	c.mu.RUnlock()

	var workers sync.WaitGroup

	errs := make(chan error, len(handlers))

	for _, handler := range handlers {
		workers.Add(1)

		go func() {
			defer workers.Done()

			if err := handler(runCtx); err != nil {
				errs <- err

				cancel()
			}
		}()
	}

	done := make(chan struct{})

	go func() {
		workers.Wait()
		close(done)
	}()

	select {
	case <-runCtx.Done():
	case <-done:
	}

	close(c.stopping)
	<-done

	c.mu.Lock()

	for _, channel := range c.channels {
		close(channel)
	}

	c.mu.Unlock()

	select {
	case err := <-errs:
		return fmt.Errorf("conveyer handler: %w", err)
	default:
		return nil
	}
}

func (c *Conveyer) Send(input, data string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	select {
	case <-c.stopping:
		return ErrStopped
	default:
	}

	channel, ok := c.channels[input]
	if !ok {
		return ErrChanNotFound
	}

	select {
	case channel <- data:
		return nil
	case <-c.stopping:
		return ErrStopped
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, found := c.channels[output]
	if !found {
		return "", ErrChanNotFound
	}

	value, open := <-channel
	if !open {
		return undefined, nil
	}

	return value, nil
}
