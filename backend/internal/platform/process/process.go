// Package process provides the shared lifecycle for Antrein process entry points.
package process

import (
	"context"
	"fmt"
	"io"
	"os/signal"
	"sync"
	"syscall"
)

// Main runs work until it returns or the process is asked to stop, and returns
// the exit code. A clean stop after SIGINT or SIGTERM is a success.
func Main(name string, errors io.Writer, work func(ctx context.Context) error) int {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := work(ctx); err != nil {
		_, _ = fmt.Fprintf(errors, "antrein %s failed: %v\n", name, err)
		return 1
	}
	return 0
}

// Group runs every task together. The first failure stops the others, and all
// of them finish before Group returns.
func Group(ctx context.Context, tasks ...func(ctx context.Context) error) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	var wait sync.WaitGroup
	var once sync.Once
	var first error
	for _, task := range tasks {
		wait.Go(func() {
			if err := task(ctx); err != nil {
				once.Do(func() { first = err })
				cancel(err)
			}
		})
	}
	wait.Wait()
	return first
}
