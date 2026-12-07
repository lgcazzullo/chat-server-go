package e2e_test

import (
	"net/http"
	"sync"
	"testing"

	"github.com/luiscazzullo/chat-server/test/e2e/driver"
)

// loginsDuring runs n logins with password concurrently with replace, and
// returns the Sesiones those logins started.
func loginsDuring(d *driver.Driver, email, password string, n int, replace func()) []*driver.User {
	var (
		mu       sync.Mutex
		sessions []*driver.User
		wg       sync.WaitGroup
	)
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if u, ok := d.TryLogin(email, password); ok {
				mu.Lock()
				sessions = append(sessions, u)
				mu.Unlock()
			}
		}()
	}
	replace()
	wg.Wait()
	return sessions
}

// A login that checked the old password while the reset was committing must
// not leave behind a Sesión the reset missed (spec stories 36 and 38).
func TestNoSessionStartedWithTheOldPasswordOutlivesAReset(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	d.ForgotPassword(alice.Email)
	token := d.LatestRecoveryToken(alice.Email)

	sessions := loginsDuring(d, alice.Email, driver.DefaultPassword, 20, func() {
		d.API.ResetPassword(token, "a brand new password").ExpectStatus(http.StatusNoContent)
	})

	for _, s := range sessions {
		d.RefreshRejected(s.Session.RefreshToken)
	}
}

// Likewise for a change of password (spec story 32).
func TestNoSessionStartedWithTheOldPasswordOutlivesAChange(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	sessions := loginsDuring(d, alice.Email, driver.DefaultPassword, 20, func() {
		alice.ChangePassword("a brand new password")
	})

	for _, s := range sessions {
		d.RefreshRejected(s.Session.RefreshToken)
	}
}
