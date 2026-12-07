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
	"log"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/luiscazzullo/chat-server/internal/bootstrap"
	"github.com/luiscazzullo/chat-server/internal/platform/config"
	"github.com/luiscazzullo/chat-server/internal/platform/db"
	"github.com/luiscazzullo/chat-server/internal/shared"
	"github.com/luiscazzullo/chat-server/test/internal/pgtest"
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

	adminURL, stop, err := pgtest.Server(ctx)
	if err != nil {
		log.Printf("e2e: %v", err)
		return 1
	}
	defer stop()
	suite.adminURL = adminURL

	suite.template = "chat_e2e_tmpl_" + pgtest.RandomSuffix()
	if err := pgtest.CreateDatabase(ctx, suite.adminURL, suite.template, ""); err != nil {
		log.Printf("e2e: create template: %v", err)
		return 1
	}
	defer func() {
		if err := pgtest.DropDatabase(context.Background(), suite.adminURL, suite.template); err != nil {
			log.Printf("e2e: drop template: %v", err)
		}
	}()
	if err := db.Migrate(ctx, pgtest.WithDatabase(adminURL, suite.template)); err != nil {
		log.Printf("e2e: migrate template: %v", err)
		return 1
	}

	return m.Run()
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
	perIP, perEmail    RateLimit
	trustedProxies     []string
	friendshipPageSize int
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

// WithFriendshipPageSize builds the server with pages of n items in the
// Amistad lists, so a test can span several pages with few items.
func WithFriendshipPageSize(n int) Option {
	return func(s *settings) { s.friendshipPageSize = n }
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

	name := "chat_e2e_" + pgtest.RandomSuffix()
	if err := pgtest.CreateDatabase(ctx, suite.adminURL, name, suite.template); err != nil {
		t.Fatalf("e2e: create test database: %v", err)
	}
	t.Cleanup(func() {
		if err := pgtest.DropDatabase(context.Background(), suite.adminURL, name); err != nil {
			t.Errorf("e2e: drop test database: %v", err)
		}
	})

	pool, err := db.Connect(ctx, pgtest.WithDatabase(suite.adminURL, name))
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

		FriendshipPageSize: set.friendshipPageSize,
	})
	if err != nil {
		t.Fatalf("e2e: build server: %v", err)
	}
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close) // registered last, so it runs before the pool closes

	return &H{t: t, baseURL: srv.URL, dbName: name, pool: pool, Clock: clock, Mailer: mailer, Events: events}
}
