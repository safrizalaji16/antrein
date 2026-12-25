// Command worker dispatches events and settles deadlines and retention.
package main

import (
	"context"
	"os"

	"github.com/safrizalaji16/antrein/backend/internal/platform/bootstrap"
	"github.com/safrizalaji16/antrein/backend/internal/platform/process"
)

func main() {
	os.Exit(process.Main("worker", os.Stderr, func(ctx context.Context) error {
		modules, err := bootstrap.Open(ctx, "worker", os.Getenv, os.Stdout)
		if err != nil {
			return err
		}
		return modules.RunWorker(ctx)
	}))
}
