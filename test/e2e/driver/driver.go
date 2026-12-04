// Package driver is the typed, actor-level API e2e tests are written against
// (ADR-0011). It is the only place that knows the wire format, so a change to
// a request or response shape touches the driver and not every test.
package driver

import (
	"testing"

	"github.com/luiscazzullo/chat-server/test/e2e"
)

// Driver drives one isolated server. H is exposed for contract tests that
// need raw HTTP, the clock or the captured mail.
type Driver struct {
	t *testing.T
	H *e2e.H
}

// New starts a fresh, isolated server for the test.
func New(t *testing.T) *Driver {
	t.Helper()
	return &Driver{t: t, H: e2e.New(t)}
}

// Register submits a registration as a visitor.
func (d *Driver) Register(email, username, password string) *e2e.Response {
	d.t.Helper()
	return d.H.Post("/auth/register", map[string]string{
		"email":    email,
		"username": username,
		"password": password,
	})
}

// VerifyEmail presents a verification token.
func (d *Driver) VerifyEmail(token string) *e2e.Response {
	d.t.Helper()
	return d.H.Post("/auth/verify-email", map[string]string{"token": token})
}

// VerifyFromMail presents the token of the latest verification mail sent to
// email, failing the test if there is none.
func (d *Driver) VerifyFromMail(email string) *e2e.Response {
	d.t.Helper()
	tokens := d.VerificationTokens(email)
	if len(tokens) == 0 {
		d.t.Fatalf("no verification mail was sent to %s", email)
	}
	return d.VerifyEmail(tokens[len(tokens)-1])
}

// ResendVerification asks for a new verification mail.
func (d *Driver) ResendVerification(email string) *e2e.Response {
	d.t.Helper()
	return d.H.Post("/auth/resend-verification", map[string]string{"email": email})
}

// VerificationTokens returns the tokens of every verification mail sent to
// email, oldest first.
func (d *Driver) VerificationTokens(email string) []string {
	return d.H.Mailer.Tokens(email, e2e.MailVerifyEmail)
}

// ReceivedRegistrationNotice reports whether email's owner was warned that
// someone tried to register with it.
func (d *Driver) ReceivedRegistrationNotice(email string) bool {
	return len(d.H.Mailer.Of(email, e2e.MailRegistrationAttempt)) > 0
}
