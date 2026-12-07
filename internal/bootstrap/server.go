// Package bootstrap is the composition root: the only place that knows every
// feature and wires their ports together. Both cmd/server and the e2e harness
// build the server through New, so tests exercise production wiring.
package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"runtime"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	friendshiphttp "github.com/luiscazzullo/chat-server/internal/friendship/adapters/http"
	friendshippg "github.com/luiscazzullo/chat-server/internal/friendship/adapters/pg"
	friendship "github.com/luiscazzullo/chat-server/internal/friendship/app"
	identityhttp "github.com/luiscazzullo/chat-server/internal/identity/adapters/http"
	identitymail "github.com/luiscazzullo/chat-server/internal/identity/adapters/mail"
	identitypg "github.com/luiscazzullo/chat-server/internal/identity/adapters/pg"
	identityratelimit "github.com/luiscazzullo/chat-server/internal/identity/adapters/ratelimit"
	identity "github.com/luiscazzullo/chat-server/internal/identity/app"
	"github.com/luiscazzullo/chat-server/internal/platform/argon2id"
	"github.com/luiscazzullo/chat-server/internal/platform/config"
	"github.com/luiscazzullo/chat-server/internal/platform/httpx"
	"github.com/luiscazzullo/chat-server/internal/platform/jwt"
	"github.com/luiscazzullo/chat-server/internal/shared"
)

// Options holds the dependencies tests may replace. Zero values mean production defaults.
type Options struct {
	Clock shared.Clock
	// Mailer defaults to writing each mail as a JSON file into MailDir when
	// that is set, and to logging it otherwise.
	Mailer identity.Mailer
	// MailDir is where the default Mailer writes mails, created if needed;
	// empty means log them. Ignored when Mailer is set.
	MailDir string
	// RateLimiter defaults to NewRateLimiter with the default rate limits.
	RateLimiter identity.RateLimiter
	// TrustedProxies are the IPs and CIDRs of the reverse proxies whose
	// X-Forwarded-For names the client. None by default: the client is the
	// connection's peer.
	TrustedProxies []string
	// Events carries the events features publish. It is the concrete
	// in-memory bus, not the EventPublisher port, because subscribers (tests
	// today, Mensajería later) need Subscribe (ADR-0010).
	Events *shared.InMemoryEventBus
	// FriendshipPageSize is how many items a page of an Amistad list holds;
	// zero means friendship.DefaultPageSize.
	FriendshipPageSize int
}

func (o Options) withDefaults() Options {
	if o.Clock == nil {
		o.Clock = shared.SystemClock{}
	}
	if o.Mailer == nil {
		o.Mailer = identitymail.LogMailer{}
	}
	if o.RateLimiter == nil {
		o.RateLimiter = NewRateLimiter(config.DefaultRateLimitPerIP, config.DefaultRateLimitPerEmail)
	}
	if o.Events == nil {
		o.Events = shared.NewInMemoryEventBus()
	}
	return o
}

// NewRateLimiter is the v1, in-memory RateLimiter (ADR-0010), capping the
// rate-limited Identity flows per client IP and per normalized email.
func NewRateLimiter(perIP, perEmail config.RateLimit) identity.RateLimiter {
	return identityratelimit.New(perIP, perEmail)
}

// Secrets are the configuration values that have no default.
type Secrets struct {
	// JWTSecret signs the access tokens; at least jwt.MinSecretLength bytes.
	JWTSecret []byte
}

// New builds the HTTP handler with every route registered.
func New(pool *pgxpool.Pool, secrets Secrets, opts Options) (http.Handler, error) {
	if opts.Mailer == nil && opts.MailDir != "" {
		mailer, err := identitymail.NewFileMailer(opts.MailDir)
		if err != nil {
			return nil, err
		}
		opts.Mailer = mailer
	}
	opts = opts.withDefaults()

	accessTokens, err := jwt.New(secrets.JWTSecret)
	if err != nil {
		return nil, err
	}
	identitySvc, err := identity.NewService(context.Background(), identity.Deps{
		Users:    identitypg.NewUserRepository(pool),
		Tokens:   identitypg.NewOneTimeTokenRepository(pool),
		Sessions: identitypg.NewSessionRepository(pool),
		// argon2id is CPU-bound with one thread, so more parallel hashes than
		// GOMAXPROCS add memory but no throughput.
		Hasher:       argon2id.New(argon2id.DefaultParams, runtime.GOMAXPROCS(0)),
		AccessTokens: accessTokens,
		Mailer:       opts.Mailer,
		RateLimiter:  opts.RateLimiter,
		Events:       opts.Events,
		Clock:        opts.Clock,
		IDs:          shared.UUIDv7Generator{},
	})
	if err != nil {
		return nil, err
	}
	friendshipSvc := friendship.NewService(friendship.Deps{
		Repo:     friendshippg.NewFriendshipRepository(pool),
		Users:    userDirectory{identitySvc},
		Clock:    opts.Clock,
		IDs:      shared.UUIDv7Generator{},
		PageSize: opts.FriendshipPageSize,
	})

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	// The client IP, which rate limits count against, is the connection's
	// peer unless that is a trusted proxy: trusting X-Forwarded-For from
	// anyone would let a client pick it.
	if err := r.SetTrustedProxies(opts.TrustedProxies); err != nil {
		return nil, fmt.Errorf("bootstrap: trusted proxies: %w", err)
	}
	r.Use(gin.Recovery(), httpx.LimitBody(httpx.MaxBodyBytes))

	r.NoRoute(func(c *gin.Context) { httpx.WriteError(c, httpx.ErrNotFound) })
	r.GET("/healthz", healthz(pool))
	requireBearer := httpx.RequireBearer(accessTokens, opts.Clock)
	identityhttp.Register(r, identitySvc, requireBearer)
	friendshiphttp.Register(r, friendshipSvc, requireBearer)

	return r, nil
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
