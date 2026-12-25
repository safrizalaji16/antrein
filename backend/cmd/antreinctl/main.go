// Command antreinctl performs controlled operator tasks. It connects with the
// schema owner's DATABASE_URL and is never part of a serving container.
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/safrizalaji16/antrein/backend/internal/platform/bootstrap"
	"github.com/safrizalaji16/antrein/backend/internal/platform/clock"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/process"
	schedules "github.com/safrizalaji16/antrein/backend/internal/schedules/domain"
)

const usage = `Usage: antreinctl <command>

  migrate up                          apply pending migrations
  migrate down <steps>                roll back a bounded number of migrations
  migrate version                     print the current schema version
  create-admin <login> <name>         create a global Administrator; reads the password from stdin
  seed                                fill an empty development database; needs SEED_PASSWORD
  retention                           run the deletion job once, for example after a restore
  outbox list                         list dead letters
  outbox redrive <event-id> <login>   retry one dead letter on behalf of an Administrator
  healthcheck <url>                   exit 0 when the URL answers 200
`

var errUsage = errors.New("unknown or incomplete command\n\n" + usage)

func main() {
	os.Exit(process.Main("ctl", os.Stderr, func(ctx context.Context) error {
		return run(bootstrap.WithRequest(ctx), os.Args[1:], os.Getenv, os.Stdin, os.Stdout)
	}))
}

func run(ctx context.Context, arguments []string, getenv func(string) string, input io.Reader, output io.Writer) error {
	command := strings.Join(arguments[:min(len(arguments), 2)], " ")
	switch {
	case command == "migrate up":
		version, err := bootstrap.MigrateUp(getenv("DATABASE_URL"))
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(output, "schema version %d\n", version)
		return err
	case command == "migrate down" && len(arguments) == 3:
		return migrateDown(getenv("DATABASE_URL"), arguments[2], output)
	case command == "migrate version":
		migrator, err := bootstrap.Migrator(getenv("DATABASE_URL"))
		if err != nil {
			return err
		}
		defer func() { _, _ = migrator.Close() }()
		version, dirty, err := migrator.Version()
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(output, "schema version %d (dirty: %t)\n", version, dirty)
		return err
	case len(arguments) == 3 && arguments[0] == "create-admin":
		return createAdmin(ctx, getenv, arguments[1], arguments[2], input, output)
	case command == "seed":
		return seed(ctx, getenv, output)
	case command == "retention":
		modules, err := bootstrap.Open(ctx, "ctl", getenv, output)
		if err != nil {
			return err
		}
		defer modules.DB.Pool.Close()
		return modules.Retention.Run(ctx)
	case command == "outbox list":
		return withDatabase(ctx, getenv, func(database *db.DB) error { return deadLetters(ctx, database, output) })
	case command == "outbox redrive" && len(arguments) == 4:
		return withDatabase(ctx, getenv, func(database *db.DB) error {
			return bootstrap.Redrive(ctx, database, clock.System, arguments[2], arguments[3])
		})
	case len(arguments) == 2 && arguments[0] == "healthcheck":
		return healthcheck(ctx, arguments[1])
	}
	return errUsage
}

func withDatabase(ctx context.Context, getenv func(string) string, work func(database *db.DB) error) error {
	database, err := db.Open(ctx, getenv("DATABASE_URL"), 2, 30*time.Second)
	if err != nil {
		return err
	}
	defer database.Pool.Close()
	return work(database)
}

func migrateDown(url, value string, output io.Writer) error {
	steps, err := strconv.Atoi(value)
	if err != nil || steps < 1 {
		return errors.New("steps must be a positive number")
	}
	migrator, err := bootstrap.Migrator(url)
	if err != nil {
		return err
	}
	defer func() { _, _ = migrator.Close() }()
	if err := migrator.Steps(-steps); err != nil {
		return fmt.Errorf("roll back: %w", err)
	}
	_, err = fmt.Fprintf(output, "rolled back %d migration(s)\n", steps)
	return err
}

func createAdmin(ctx context.Context, getenv func(string) string, login, name string, input io.Reader, output io.Writer) error {
	password, err := bufio.NewReader(input).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("read password: %w", err)
	}
	organization := getenv("ORGANIZATION_NAME")
	if organization == "" {
		organization = "Organisasi"
	}
	return withDatabase(ctx, getenv, func(database *db.DB) error {
		if _, err := bootstrap.CreateAdmin(ctx, database, clock.System, organization, name, login, strings.TrimRight(password, "\r\n")); err != nil {
			return err
		}
		_, err := fmt.Fprintf(output, "administrator %s created\n", login)
		return err
	})
}

func seed(ctx context.Context, getenv func(string) string, output io.Writer) error {
	start, end := schedules.Clock(7*60), schedules.Clock(21*60)
	if getenv("SEED_ALWAYS_OPEN") == "true" {
		start, end = 0, 23*60+59
	}
	modules, err := bootstrap.Open(ctx, "ctl", getenv, output)
	if err != nil {
		return err
	}
	defer modules.DB.Pool.Close()
	switch err := modules.Seed(ctx, getenv("SEED_PASSWORD"), start, end); {
	case errors.Is(err, bootstrap.ErrSeeded):
		_, err = fmt.Fprintln(output, "already seeded; nothing changed")
		return err
	case err != nil:
		return err
	}
	_, err = fmt.Fprintln(output, "seeded synthetic organization, locations, services, counters, and accounts")
	return err
}

func deadLetters(ctx context.Context, database *db.DB, output io.Writer) error {
	items, err := bootstrap.DeadLetters(ctx, database)
	if err != nil {
		return err
	}
	for _, item := range items {
		if _, err := fmt.Fprintf(output, "%s  %s  attempts=%d  dead=%s  %s\n", item.ID, item.Type, item.Attempts, item.DeadAt.UTC().Format(time.RFC3339), item.Error); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintf(output, "%d dead letter(s)\n", len(items))
	return err
}

func healthcheck(ctx context.Context, url string) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", response.StatusCode)
	}
	return nil
}
