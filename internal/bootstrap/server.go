// Package bootstrap is the composition root: the only place that knows every
// feature and wires their ports together. Both cmd/server and the e2e harness
// build the server through New, so tests exercise production wiring.
package bootstrap

import (
	"log/slog"
	"net/http"
	"runtime"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	identityhttp "github.com/luiscazzullo/chat-server/internal/identity/adapters/http"
	identitymail "github.com/luiscazzullo/chat-server/internal/identity/adapters/mail"
	identitypg "github.com/luiscazzullo/chat-server/internal/identity/adapters/pg"
	identity "github.com/luiscazzullo/chat-server/internal/identity/app"
	"github.com/luiscazzullo/chat-server/internal/platform/argon2id"
	"github.com/luiscazzullo/chat-server/internal/platform/httpx"
	"github.com/luiscazzullo/chat-server/internal/shared"
)

// Options holds the dependencies tests may replace. Zero values mean production defaults.
type Options struct {
	Clock  shared.Clock
	Mailer identity.Mailer
}

func (o Options) withDefaults() Options {
	if o.Clock == nil {
		o.Clock = shared.SystemClock{}
	}
	if o.Mailer == nil {
		o.Mailer = identitymail.LogMailer{}
	}
	return o
}

// New builds the HTTP handler with every route registered.
func New(pool *pgxpool.Pool, opts Options) http.Handler {
	opts = opts.withDefaults()

	identitySvc := identity.NewService(identity.Deps{
		Users:  identitypg.NewUserRepository(pool),
		Tokens: identitypg.NewOneTimeTokenRepository(pool),
		// argon2id is CPU-bound with one thread, so more parallel hashes than
		// GOMAXPROCS add memory but no throughput.
		Hasher: argon2id.New(argon2id.DefaultParams, runtime.GOMAXPROCS(0)),
		Mailer: opts.Mailer,
		Clock:  opts.Clock,
		IDs:    shared.UUIDv7Generator{},
	})

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	r.NoRoute(func(c *gin.Context) { httpx.WriteError(c, httpx.ErrNotFound) })
	r.GET("/healthz", healthz(pool))
	identityhttp.Register(r, identitySvc)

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
