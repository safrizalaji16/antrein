// Command api serves the Antrein HTTP and SSE API.
package main

import (
	"context"
	"os"

	"github.com/safrizalaji16/antrein/backend/internal/platform/bootstrap"
	"github.com/safrizalaji16/antrein/backend/internal/platform/process"
)

func main() {
	os.Exit(process.Main("api", os.Stderr, func(ctx context.Context) error {
		modules, err := bootstrap.Open(ctx, "api", os.Getenv, os.Stdout)
		if err != nil {
			return err
		}
		return modules.RunAPI(ctx)
	}))
}
