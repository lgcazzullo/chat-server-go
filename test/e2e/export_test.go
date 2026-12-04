package e2e

import (
	"context"
)

// Helpers below exist only to test the harness itself (compiled into the
// e2e test binary, never into feature tests' API). They read the test's
// database directly, which is acceptable here because the database is the
// behavior under test.

func (h *H) DatabaseName() string { return h.dbName }

func (h *H) WriteIsolationMarker(v string) {
	h.t.Helper()
	ctx := context.Background()
	if _, err := h.pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS e2e_isolation_marker (v text)`); err != nil {
		h.t.Fatalf("create marker table: %v", err)
	}
	if _, err := h.pool.Exec(ctx, `INSERT INTO e2e_isolation_marker (v) VALUES ($1)`, v); err != nil {
		h.t.Fatalf("insert marker: %v", err)
	}
}

func (h *H) IsolationMarkers() []string {
	h.t.Helper()
	rows, err := h.pool.Query(context.Background(), `SELECT v FROM e2e_isolation_marker ORDER BY v`)
	if err != nil {
		h.t.Fatalf("query markers: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			h.t.Fatalf("scan marker: %v", err)
		}
		out = append(out, v)
	}
	return out
}

// BreakDatabase closes the server's pool, so every query fails from now on.
func (h *H) BreakDatabase() { h.pool.Close() }
