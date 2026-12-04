// Package bootstrap is the composition root: the only place that knows every
// feature and wires their ports together. Both cmd/server and the e2e harness
// build the server through New, so tests exercise production wiring.
package bootstrap

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/luiscazzullo/chat-server/internal/platform/httpx"
	"github.com/luiscazzullo/chat-server/internal/shared"
)

// Options holds the dependencies tests may replace. Zero values mean production defaults.
type Options struct {
	Clock shared.Clock
}

func (o Options) withDefaults() Options {
	if o.Clock == nil {
		o.Clock = shared.SystemClock{}
	}
	return o
}

// New builds the HTTP handler with every route registered.
func New(pool *pgxpool.Pool, opts Options) http.Handler {
	_ = opts.withDefaults() // features consume these as they are added

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	r.NoRoute(func(c *gin.Context) { httpx.WriteError(c, httpx.ErrNotFound) })
	r.GET("/healthz", healthz(pool))

	return r
}

func healthz(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := pool.Ping(c.Request.Context()); err != nil {
			slog.WarnContext(c.Request.Context(), "healthz: database ping failed", "err", err)
			httpx.WriteError(c, httpx.ErrDatabaseUnavailable)
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}
}
