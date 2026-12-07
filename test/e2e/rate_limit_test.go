package e2e_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/luiscazzullo/chat-server/test/e2e"
	"github.com/luiscazzullo/chat-server/test/e2e/driver"
)

// expectRateLimited asserts res is a 429 rate_limited telling the client to
// wait a positive whole number of seconds, at most window.
func expectRateLimited(t *testing.T, res *e2e.Response, window time.Duration) {
	t.Helper()
	res.ExpectStatus(http.StatusTooManyRequests)
	res.ExpectErrorCode("rate_limited")
	raw := res.Header.Get("Retry-After")
	secs, err := strconv.Atoi(raw)
	if err != nil || secs < 1 || time.Duration(secs)*time.Second > window {
		t.Fatalf("Retry-After = %q, want whole seconds in [1, %d]", raw, int(window.Seconds()))
	}
}

func TestLoginIsLimitedPerIP(t *testing.T) {
	t.Parallel()
	window := 15 * time.Minute
	d := driver.New(t, e2e.WithRateLimits(e2e.RateLimit{Limit: 3, Window: window}, e2e.Unlimited))

	for _, email := range []string{"a@example.com", "b@example.com", "c@example.com"} {
		d.API.Login(email, "wrong password").ExpectStatus(http.StatusUnauthorized)
	}

	expectRateLimited(t, d.API.Login("d@example.com", "wrong password"), window)
}

func TestLoginIsLimitedPerNormalizedEmail(t *testing.T) {
	t.Parallel()
	window := 15 * time.Minute
	d := driver.New(t, e2e.WithRateLimits(e2e.Unlimited, e2e.RateLimit{Limit: 2, Window: window}))

	d.API.Login("Ana@X.com", "wrong password").ExpectStatus(http.StatusUnauthorized)
	d.API.Login("ana@x.com", "wrong password").ExpectStatus(http.StatusUnauthorized)

	expectRateLimited(t, d.API.Login("ANA@x.COM", "wrong password"), window)
	d.API.Login("bob@x.com", "wrong password").ExpectStatus(http.StatusUnauthorized)
}

func TestRateLimitedClientMayRetryOnceTheWindowHasPassedAndIsLimitedAgain(t *testing.T) {
	t.Parallel()
	window := 15 * time.Minute
	d := driver.New(t, e2e.WithRateLimits(e2e.Unlimited, e2e.RateLimit{Limit: 1, Window: window}))
	alice := d.RegisterVerified("alice") // spends the email's only login

	expectRateLimited(t, d.API.Login(alice.Email, alice.Password), window)
	d.H.Clock.Advance(window - time.Second)
	expectRateLimited(t, d.API.Login(alice.Email, alice.Password), time.Second)

	d.H.Clock.Advance(time.Second)
	d.Login(alice.Email, alice.Password) // opens a new window

	expectRateLimited(t, d.API.Login(alice.Email, alice.Password), window)
}

func TestRateLimitedLoginLooksTheSameWhetherOrNotTheEmailExists(t *testing.T) {
	t.Parallel()
	window := 15 * time.Minute
	d := driver.New(t, e2e.WithRateLimits(e2e.Unlimited, e2e.RateLimit{Limit: 1, Window: window}))
	alice := d.RegisterVerified("alice") // spends alice's only login
	d.API.Login("nobody@example.com", "wrong password").ExpectStatus(http.StatusUnauthorized)

	known := d.API.Login(alice.Email, alice.Password)
	unknown := d.API.Login("nobody@example.com", alice.Password)

	expectRateLimited(t, known, window)
	unknown.ExpectSameAs(known)
	if got, want := unknown.Header.Get("Retry-After"), known.Header.Get("Retry-After"); got != want {
		t.Fatalf("Retry-After = %q for an unknown email, %q for a known one", got, want)
	}
}

// Register, resend-verification and forgot-password are limited like login,
// per IP and per normalized email, without revealing whether the email exists.
func TestMailSendingFlowsAreRateLimited(t *testing.T) {
	t.Parallel()
	window := 10 * time.Minute
	flows := []struct {
		name string
		call func(api driver.API, email string) *e2e.Response
	}{
		{"register", func(api driver.API, email string) *e2e.Response {
			local, _, _ := strings.Cut(email, "@")
			return api.Register(email, "u_"+strings.ToLower(local), driver.DefaultPassword)
		}},
		{"resend-verification", driver.API.ResendVerification},
		{"forgot-password", driver.API.ForgotPassword},
	}
	for _, flow := range flows {
		t.Run(flow.name+"/per IP", func(t *testing.T) {
			t.Parallel()
			d := driver.New(t, e2e.WithRateLimits(e2e.RateLimit{Limit: 2, Window: window}, e2e.Unlimited))
			flow.call(d.API, "a@example.com").ExpectStatus(http.StatusAccepted)
			flow.call(d.API, "bb@example.com").ExpectStatus(http.StatusAccepted)

			expectRateLimited(t, flow.call(d.API, "ccc@example.com"), window)
		})
		t.Run(flow.name+"/per normalized email, existing or not", func(t *testing.T) {
			t.Parallel()
			d := driver.New(t, e2e.WithRateLimits(e2e.Unlimited, e2e.RateLimit{Limit: 1, Window: window}))
			d.Register("ana@x.com", "ana", driver.DefaultPassword)
			if flow.name != "register" {
				flow.call(d.API, "ana@x.com").ExpectStatus(http.StatusAccepted)
			}
			flow.call(d.API, "nobody@x.com").ExpectStatus(http.StatusAccepted)

			known := flow.call(d.API, "Ana@X.com")
			expectRateLimited(t, known, window)
			flow.call(d.API, "NoBody@x.com").ExpectSameAs(known)

			d.H.Clock.Advance(window)
			flow.call(d.API, "Ana@X.com").ExpectStatus(http.StatusAccepted)
		})
	}
}
