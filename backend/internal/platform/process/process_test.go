package process

import (
	"bytes"
	"context"
	"errors"
	"syscall"
	"testing"
	"time"
)

func TestMainStopsCleanlyOnSignal(t *testing.T) {
	var output bytes.Buffer
	code := Main("api", &output, func(ctx context.Context) error {
		if err := syscall.Kill(syscall.Getpid(), syscall.SIGTERM); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(5 * time.Second):
			return errors.New("the signal did not cancel the context")
		}
	})
	if code != 0 || output.Len() != 0 {
		t.Fatalf("code = %d, output = %q", code, output.String())
	}
}

func TestMainReportsFailure(t *testing.T) {
	var output bytes.Buffer
	code := Main("worker", &output, func(context.Context) error { return errors.New("boom") })
	if code != 1 || output.String() != "antrein worker failed: boom\n" {
		t.Fatalf("code = %d, output = %q", code, output.String())
	}
}

func TestGroupStopsEveryTaskAfterTheFirstFailure(t *testing.T) {
	failure := errors.New("listener failed")
	stopped := false
	err := Group(t.Context(),
		func(ctx context.Context) error {
			<-ctx.Done()
			stopped = true
			return nil
		},
		func(context.Context) error { return failure })
	if !errors.Is(err, failure) || !stopped {
		t.Fatalf("err = %v, stopped = %v", err, stopped)
	}
}
