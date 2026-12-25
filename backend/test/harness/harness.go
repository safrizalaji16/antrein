// Package harness runs the real API and worker modules against a real
// PostgreSQL server. Each test gets its own database cloned from a migrated,
// seeded template, and connects with the same least-privilege roles as a
// deployment, so a missing grant fails a test.
package harness

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/safrizalaji16/antrein/backend/internal/platform/bootstrap"
	"github.com/safrizalaji16/antrein/backend/internal/platform/config"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/httpserver"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	realtimeapp "github.com/safrizalaji16/antrein/backend/internal/realtime/app"
)

const (
	// Password belongs to every synthetic account.
	Password = "sandi-uji-panjang"
	origin   = "https://antrein.test"
	template = "antrein_template"
)

// Start is the default test clock: Monday 7 December 2026, 08:00 in Jakarta.
// The seeded services are open 07:00–21:00 local time.
var Start = time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC)

var (
	server    string // superuser URL of the maintenance database
	databases atomic.Int64
)

// Run starts PostgreSQL once per test binary. TEST_DATABASE_URL reuses an
// existing disposable server instead of starting a container.
func Run(m *testing.M) int {
	ctx := context.Background()
	server = os.Getenv("TEST_DATABASE_URL")
	if server == "" {
		container, err := postgres.Run(ctx, "postgres:18-alpine", postgres.WithDatabase("postgres"), postgres.WithUsername("postgres"), postgres.WithPassword("test"),
			testcontainers.WithCmdArgs("-c", "fsync=off", "-c", "max_connections=400"), postgres.BasicWaitStrategies())
		defer func() { _ = testcontainers.TerminateContainer(container) }()
		if err != nil {
			fmt.Fprintln(os.Stderr, "start PostgreSQL:", err)
			return 1
		}
		if server, err = container.ConnectionString(ctx, "sslmode=disable"); err != nil {
			fmt.Fprintln(os.Stderr, "connection string:", err)
			return 1
		}
	}
	if err := prepare(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "prepare template:", err)
		return 1
	}
	return m.Run()
}

// databaseURL points at one database, optionally as a runtime login role.
func databaseURL(name, role string) string {
	parsed, err := url.Parse(server)
	if err != nil {
		panic(err)
	}
	parsed.Path = "/" + name
	if role != "" {
		parsed.User = url.UserPassword(role, "test")
	}
	return parsed.String()
}

func execute(ctx context.Context, name string, statements ...string) error {
	connection, err := pgx.Connect(ctx, databaseURL(name, ""))
	if err != nil {
		return err
	}
	defer func() { _ = connection.Close(ctx) }()
	for _, statement := range statements {
		if _, err := connection.Exec(ctx, statement); err != nil {
			return fmt.Errorf("%s: %w", statement, err)
		}
	}
	return nil
}

// templateName isolates test binaries that share one server.
func templateName() string { return fmt.Sprintf("%s_%d", template, os.Getpid()) }

func prepare(ctx context.Context) error {
	name := templateName()
	if err := execute(ctx, strings.TrimPrefix(mustParse(server).Path, "/"), `CREATE DATABASE `+name); err != nil {
		return err
	}
	if _, err := bootstrap.MigrateUp(databaseURL(name, "")); err != nil {
		return err
	}
	if err := execute(ctx, name, `DO $$ BEGIN
		IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'test_api') THEN
			CREATE ROLE test_api LOGIN PASSWORD 'test' IN ROLE antrein_api;
			CREATE ROLE test_worker LOGIN PASSWORD 'test' IN ROLE antrein_worker;
		END IF;
	EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL; END $$`); err != nil {
		return err
	}
	modules, err := connect(ctx, databaseURL(name, ""), func() time.Time { return Start.AddDate(0, 0, -3) }, io.Discard)
	if err != nil {
		return err
	}
	defer modules.DB.Pool.Close()
	if err := modules.Seed(bootstrap.WithRequest(ctx), Password, 7*60, 21*60); err != nil {
		return err
	}
	_, err = modules.Dispatcher.Run(ctx)
	return err
}

func mustParse(value string) *url.URL {
	parsed, err := url.Parse(value)
	if err != nil {
		panic(err)
	}
	return parsed
}

func connect(ctx context.Context, address string, now func() time.Time, logs io.Writer) (*bootstrap.Modules, error) {
	values := map[string]string{"APP_ENV": "test", "DATABASE_URL": address, "PUBLIC_APP_URL": origin, "RATE_LIMIT_ENABLED": "false", "DATABASE_MAX_CONNS": "24"}
	for index, name := range []string{"SESSION_TOKEN_PEPPER", "CSRF_SECRET", "FIELD_ENCRYPTION_KEY", "PII_DIGEST_KEY", "PUBLIC_TOKEN_KEY", "CHECK_IN_QR_KEY", "DELETION_LEDGER_KEY"} {
		// Base64 of 32 bytes; test-only and different for every purpose.
		values[name] = strings.Repeat(string(rune('A'+index)), 42) + "A="
	}
	cfg, err := config.Load(func(name string) string { return values[name] })
	if err != nil {
		return nil, err
	}
	database, err := db.Open(ctx, cfg.DatabaseURL, cfg.DatabaseMaxConns, cfg.StatementTimeout)
	if err != nil {
		return nil, err
	}
	return bootstrap.New(cfg, database, slog.New(slog.NewJSONHandler(logs, nil)), now)
}

// Clock is a controllable time source shared by the API and the worker.
type Clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *Clock) Set(now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = now
}

func (c *Clock) Advance(step time.Duration) { c.Set(c.Now().Add(step)) }

// Env is one isolated system under test.
type Env struct {
	T      *testing.T
	Clock  *Clock
	API    *bootstrap.Modules
	Worker *bootstrap.Modules
	Owner  *pgx.Conn // superuser connection for assertions and fixtures
	Router *httpserver.Router
	Hub    *realtimeapp.Hub
	Logs   *bytes.Buffer
}

type lockedWriter struct {
	mu     sync.Mutex
	target io.Writer
}

func (w *lockedWriter) Write(data []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.target.Write(data)
}

// New clones the template database and wires both processes.
func New(t *testing.T) *Env {
	t.Helper()
	ctx := context.Background()
	name := fmt.Sprintf("antrein_%d_%d", os.Getpid(), databases.Add(1))
	maintenance := strings.TrimPrefix(mustParse(server).Path, "/")
	if err := execute(ctx, maintenance, `CREATE DATABASE `+name+` TEMPLATE `+templateName()); err != nil {
		t.Fatal(err)
	}
	env := &Env{T: t, Clock: &Clock{now: Start}, Logs: &bytes.Buffer{}}
	logs := &lockedWriter{target: env.Logs}
	var err error
	if env.API, err = connect(ctx, databaseURL(name, "test_api"), env.Clock.Now, logs); err != nil {
		t.Fatal(err)
	}
	if env.Worker, err = connect(ctx, databaseURL(name, "test_worker"), env.Clock.Now, logs); err != nil {
		t.Fatal(err)
	}
	if env.Owner, err = pgx.Connect(ctx, databaseURL(name, "")); err != nil {
		t.Fatal(err)
	}
	env.Hub = env.API.NewHub()
	env.Router = env.API.Router(env.Hub)
	t.Cleanup(func() {
		if t.Failed() {
			for line := range strings.Lines(env.Logs.String()) {
				if strings.Contains(line, `"ERROR"`) {
					t.Log(line)
				}
			}
		}
		env.API.DB.Pool.Close()
		env.Worker.DB.Pool.Close()
		_ = env.Owner.Close(ctx)
		if err := execute(ctx, maintenance, `DROP DATABASE `+name+` WITH (FORCE)`); err != nil {
			t.Error(err)
		}
	})
	return env
}

// Work runs every worker job once, as the worker process would.
func (e *Env) Work() {
	e.T.Helper()
	ctx := context.Background()
	for name, job := range map[string]func(context.Context) (int, error){
		"deadlines": e.Worker.Queues.CloseDeadlines, "restores": e.Worker.Queues.CloseRestores, "promises": e.Worker.Queues.RefreshPromises, "alerts": e.Worker.Notifications.ExpireIntents,
	} {
		if _, err := job(ctx); err != nil {
			e.T.Fatalf("%s: %v", name, err)
		}
	}
	e.Dispatch()
}

// Dispatch drains the outbox.
func (e *Env) Dispatch() {
	e.T.Helper()
	if _, err := e.Worker.Dispatcher.Run(context.Background()); err != nil {
		e.T.Fatalf("dispatch: %v", err)
	}
}

// Value reads one scalar as the database owner.
func Value[T any](e *Env, sql string, arguments ...any) T {
	e.T.Helper()
	var value T
	if err := e.Owner.QueryRow(context.Background(), sql, arguments...).Scan(&value); err != nil {
		e.T.Fatalf("%s: %v", sql, err)
	}
	return value
}

// Exec changes fixtures as the database owner.
func (e *Env) Exec(sql string, arguments ...any) {
	e.T.Helper()
	if _, err := e.Owner.Exec(context.Background(), sql, arguments...); err != nil {
		e.T.Fatalf("%s: %v", sql, err)
	}
}

// OwnerPool opens a small pool as the schema owner, like antreinctl.
func (e *Env) OwnerPool() *pgxpool.Pool {
	e.T.Helper()
	config, err := pgxpool.ParseConfig(e.Owner.Config().ConnString())
	if err != nil {
		e.T.Fatal(err)
	}
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		e.T.Fatal(err)
	}
	e.T.Cleanup(pool.Close)
	return pool
}

func (e *Env) Location(code string) string {
	e.T.Helper()
	return Value[string](e, `SELECT id::text FROM locations WHERE code = $1`, code)
}

func (e *Env) Service(location, prefix string) string {
	e.T.Helper()
	return Value[string](e, `SELECT s.id::text FROM services s JOIN locations l ON l.id = s.location_id WHERE l.code = $1 AND s.prefix = $2`, location, prefix)
}

func (e *Env) Counter(location string, number int) string {
	e.T.Helper()
	return Value[string](e, `SELECT c.id::text FROM counters c JOIN locations l ON l.id = c.location_id WHERE l.code = $1 AND c.number = $2`, location, number)
}

// Client is a browser-like caller that keeps cookies and CSRF state.
type Client struct {
	env     *Env
	mu      sync.Mutex
	cookies map[string]string
}

func (e *Env) Anonymous() *Client { return &Client{env: e, cookies: map[string]string{}} }

// Login signs in through the real endpoints.
func (e *Env) Login(login string) *Client {
	e.T.Helper()
	client := e.Anonymous()
	client.Get("/api/v1/auth/csrf").OK(e.T)
	client.Post("/api/v1/auth/login", map[string]string{"login": login, "password": Password}).OK(e.T)
	return client
}

// Cookie returns or replaces a stored cookie.
func (c *Client) Cookie(name string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cookies[name]
}

func (c *Client) SetCookie(name, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cookies[name] = value
}

// Request builds a same-origin request with the client's credentials.
func (c *Client) Request(method, path string, body any) *http.Request {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			c.env.T.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	request := httptest.NewRequestWithContext(context.Background(), method, path, reader)
	request.Header.Set("Origin", origin)
	request.Header.Set("Sec-Fetch-Site", "same-origin")
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if method != http.MethodGet {
		request.Header.Set("Idempotency-Key", ids.New())
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for name, value := range c.cookies {
		request.AddCookie(&http.Cookie{Name: name, Value: value})
	}
	if token := c.cookies["__Host-antrein-csrf"]; token != "" {
		request.Header.Set("X-CSRF-Token", token)
	}
	return request
}

// Response is a decoded API reply.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

// Send performs one exchange and checks it against the OpenAPI document.
func (c *Client) Send(request *http.Request) Response {
	var sent []byte
	if request.Body != nil {
		sent, _ = io.ReadAll(request.Body)
		request.Body = io.NopCloser(bytes.NewReader(sent))
	}
	recorder := httptest.NewRecorder()
	c.env.Router.ServeHTTP(recorder, request)
	response := Response{Status: recorder.Code, Header: recorder.Header(), Body: recorder.Body.Bytes()}
	if contract, err := LoadContract(); err != nil {
		c.env.T.Errorf("load contract: %v", err)
	} else if err := contract.Check(request, sent, response); err != nil {
		c.env.T.Errorf("contract: %v", err)
	}
	result := recorder.Result()
	defer func() { _ = result.Body.Close() }()
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, cookie := range result.Cookies() {
		if cookie.MaxAge < 0 {
			delete(c.cookies, cookie.Name)
		} else {
			c.cookies[cookie.Name] = cookie.Value
		}
	}
	return response
}

// call sends a request and, like the web client, renews an expired access
// credential once before giving up.
func (c *Client) call(method, path, key string, body any) Response {
	attempt := func() Response {
		request := c.Request(method, path, body)
		if key != "" {
			request.Header.Set("Idempotency-Key", key)
		}
		return c.Send(request)
	}
	response := attempt()
	if response.Status == http.StatusUnauthorized && c.Cookie("__Secure-antrein-refresh") != "" && c.Refresh().Status == http.StatusNoContent {
		return attempt()
	}
	return response
}

// Refresh rotates the session credentials.
func (c *Client) Refresh() Response {
	return c.Send(c.Request(http.MethodPost, "/api/v1/auth/refresh", nil))
}

func (c *Client) Get(path string) Response { return c.call(http.MethodGet, path, "", nil) }

func (c *Client) Post(path string, body any) Response { return c.PostKey(path, "", body) }

func (c *Client) Put(path string, body any) Response { return c.call(http.MethodPut, path, "", body) }

func (c *Client) Delete(path string) Response { return c.call(http.MethodDelete, path, "", nil) }

// PostKey repeats a mutation with a chosen idempotency key.
func (c *Client) PostKey(path, key string, body any) Response {
	if body == nil {
		body = struct{}{}
	}
	return c.call(http.MethodPost, path, key, body)
}

// Code is the stable error code, or an empty string.
func (r Response) Code() string {
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	_ = json.Unmarshal(r.Body, &body)
	return body.Error.Code
}

// OK fails the test unless the call succeeded.
func (r Response) OK(t testing.TB) Response {
	t.Helper()
	if r.Status < 200 || r.Status > 299 {
		t.Fatalf("status = %d: %s", r.Status, r.Body)
	}
	return r
}

// Fails asserts a stable error.
func (r Response) Fails(t testing.TB, status int, code string) {
	t.Helper()
	if r.Status != status || r.Code() != code {
		t.Fatalf("got %d %s, want %d %s: %s", r.Status, r.Code(), status, code, r.Body)
	}
}

// Decode reads the data envelope.
func Decode[T any](t testing.TB, r Response) T {
	t.Helper()
	r.OK(t)
	var body struct {
		Data T `json:"data"`
	}
	if err := json.Unmarshal(r.Body, &body); err != nil {
		t.Fatalf("decode %s: %v", r.Body, err)
	}
	return body.Data
}
