// Package pgtest provides the Postgres server the e2e and smoke suites run
// against, and creates and drops their databases on it.
//
// The server is the one at E2E_DATABASE_URL (a URL-form DSN for a role allowed
// to create databases) when set; otherwise a disposable container is started
// with testcontainers (requires Docker).
package pgtest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"

	"github.com/jackc/pgx/v5"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

// Server returns the admin URL of a Postgres server, connected to a
// maintenance database, and a function that releases it.
func Server(ctx context.Context) (adminURL string, stop func(), err error) {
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

// CreateDatabase creates database name on the server at adminURL, as a copy
// of template when template is not empty.
func CreateDatabase(ctx context.Context, adminURL, name, template string) error {
	stmt := "CREATE DATABASE " + pgx.Identifier{name}.Sanitize()
	if template != "" {
		stmt += " TEMPLATE " + pgx.Identifier{template}.Sanitize()
	}
	return execAdmin(ctx, adminURL, stmt)
}

// DropDatabase drops database name, closing its connections, if it exists.
func DropDatabase(ctx context.Context, adminURL, name string) error {
	return execAdmin(ctx, adminURL, "DROP DATABASE IF EXISTS "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)")
}

func execAdmin(ctx context.Context, adminURL, stmt string) error {
	conn, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	_, err = conn.Exec(ctx, stmt)
	return err
}

// WithDatabase returns rawURL pointing at database name instead.
func WithDatabase(rawURL, name string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		panic(fmt.Sprintf("pgtest: database URL must be URL-form: %v", err))
	}
	u.Path = "/" + name
	return u.String()
}

// RandomSuffix returns a short random hex string for unique database names.
func RandomSuffix() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
