// Package integration exercises complete use cases over HTTP against a real
// PostgreSQL server with the deployment's runtime roles.
package integration

import (
	"os"
	"testing"

	"github.com/safrizalaji16/antrein/backend/test/harness"
)

func TestMain(m *testing.M) { os.Exit(harness.Run(m)) }
