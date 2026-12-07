// Package e2e is the end-to-end harness: it builds the real server (production
// wiring, real Postgres) in-process, with replaceable time and side effects.
//
// Postgres comes from E2E_DATABASE_URL (a URL-form DSN for a role allowed to
// create databases) when set; otherwise a disposable container is started with
// testcontainers (requires Docker). Migrations run once into a template
// database and every test gets its own clone, so tests may run with t.Parallel().
package e2e

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/luiscazzullo/chat-server/internal/bootstrap"
	"github.com/luiscazzullo/chat-server/internal/platform/config"
	"github.com/luiscazzullo/chat-server/internal/platform/db"
	"github.com/luiscazzullo/chat-server/internal/shared"
)

// suite is the per-process state set up by Run.
var suite struct {
	adminURL string // connects to a maintenance database, used to create/drop databases
	template string // name of the migrated template database
}

// Run must be called from TestMain of every e2e test package.
func Run(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	ctx := context.Background()

	adminURL, stop, err := postgresURL(ctx)
	if err != nil {
		log.Printf("e2e: %v", err)
		return 1
	}
	defer stop()
	suite.adminURL = adminURL

	suite.template = "chat_e2e_tmpl_" + randomSuffix()
	if err := createDatabase(ctx, suite.template, ""); err != nil {
		log.Printf("e2e: create template: %v", err)
		return 1
	}
	defer func() {
		if err := dropDatabase(context.Background(), suite.template); err != nil {
			log.Printf("e2e: drop template: %v", err)
		}
	}()
	if err := db.Migrate(ctx, withDatabase(adminURL, suite.template)); err != nil {
		log.Printf("e2e: migrate template: %v", err)
		return 1
	}

	return m.Run()
}

func postgresURL(ctx context.Context) (string, func(), error) {
	if u := os.Getenv("E2E_DATABASE_URL"); u != "" {
		return u, func() {}, nil
	}
	ctr, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithDatabase("postgres"),
		tcpostgres.WithUsername("postgres"),
		tcpostgres.WithPassword("postgres"),
		tcpostgres.BasicWaitStrategies(),
	)
	if err != nil {
		return "", nil, fmt.Errorf("start postgres container (set E2E_DATABASE_URL to use an existing server): %w", err)
	}
	u, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = ctr.Terminate(ctx)
		return "", nil, err
	}
	return u, func() { _ = ctr.Terminate(context.Background()) }, nil
}

const jwtSecret = "e2e-only-secret-that-is-at-least-32-bytes"

// H is one test's handle on a fresh, isolated server.
type H struct {
	t       *testing.T
	baseURL string
	dbName  string
	pool    *pgxpool.Pool
	Clock   *FakeClock
	Mailer  *FakeMailer
	Events  *EventRecorder
}

// RateLimit allows Limit attempts per Window.
type RateLimit = config.RateLimit

// Unlimited is a rate limit high enough that no test reaches it: the one
// tests get unless they ask for another, and the one a rate limit test gives
// the scope it is not about.
var Unlimited = RateLimit{Limit: 1 << 30, Window: time.Minute}

type settings struct {
	perIP, perEmail RateLimit
	trustedProxies  []string
}

// Option changes how New builds the server.
type Option func(*settings)

// WithRateLimits builds the server with the real, in-memory rate limiter
// capping attempts at perIP per client IP and perEmail per email, instead
// of Unlimited for both. Every request of a test comes from the same IP.
func WithRateLimits(perIP, perEmail RateLimit) Option {
	return func(s *settings) { s.perIP, s.perEmail = perIP, perEmail }
}

// WithTrustedProxies builds the server trusting the X-Forwarded-For header
// from peers within cidrs. Tests connect from loopback.
func WithTrustedProxies(cidrs ...string) Option {
	return func(s *settings) { s.trustedProxies = cidrs }
}

// New gives the test its own database (cloned from the template) and server,
// with a FakeClock and a FakeMailer in place of the real ones, an
// EventRecorder subscribed to its event bus, and Unlimited rate limits
// unless opts say otherwise.
func New(t *testing.T, opts ...Option) *H {
	t.Helper()
	set := settings{perIP: Unlimited, perEmail: Unlimited}
	for _, o := range opts {
		o(&set)
	}
	ctx := context.Background()

	name := "chat_e2e_" + randomSuffix()
	if err := createDatabase(ctx, name, suite.template); err != nil {
		t.Fatalf("e2e: create test database: %v", err)
	}
	t.Cleanup(func() {
		if err := dropDatabase(context.Background(), name); err != nil {
			t.Errorf("e2e: drop test database: %v", err)
		}
	})

	pool, err := db.Connect(ctx, withDatabase(suite.adminURL, name))
	if err != nil {
		t.Fatalf("e2e: connect test database: %v", err)
	}
	t.Cleanup(pool.Close)

	clock := NewFakeClock(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))
	mailer := NewFakeMailer()
	bus := shared.NewInMemoryEventBus()
	events := &EventRecorder{}
	events.Record(t, bus)
	handler, err := bootstrap.New(pool, bootstrap.Secrets{JWTSecret: []byte(jwtSecret)}, bootstrap.Options{
		Clock:          clock,
		Mailer:         mailer,
		Events:         bus,
		RateLimiter:    bootstrap.NewRateLimiter(set.perIP, set.perEmail),
		TrustedProxies: set.trustedProxies,
	})
	if err != nil {
		t.Fatalf("e2e: build server: %v", err)
	}
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close) // registered last, so it runs before the pool closes

	return &H{t: t, baseURL: srv.URL, dbName: name, pool: pool, Clock: clock, Mailer: mailer, Events: events}
}

func createDatabase(ctx context.Context, name, template string) error {
	stmt := "CREATE DATABASE " + pgx.Identifier{name}.Sanitize()
	if template != "" {
		stmt += " TEMPLATE " + pgx.Identifier{template}.Sanitize()
	}
	return execAdmin(ctx, stmt)
}

func dropDatabase(ctx context.Context, name string) error {
	return execAdmin(ctx, "DROP DATABASE IF EXISTS "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)")
}

func execAdmin(ctx context.Context, stmt string) error {
	conn, err := pgx.Connect(ctx, suite.adminURL)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	_, err = conn.Exec(ctx, stmt)
	return err
}

// withDatabase returns rawURL pointing at database name instead.
func withDatabase(rawURL, name string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		panic(fmt.Sprintf("e2e: database URL must be URL-form: %v", err))
	}
	u.Path = "/" + name
	return u.String()
}

func randomSuffix() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
