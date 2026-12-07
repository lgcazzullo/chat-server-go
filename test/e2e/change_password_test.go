package e2e_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/luiscazzullo/chat-server/test/e2e/driver"
)

func TestChangedPasswordReplacesTheOldOneForLogin(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	alice.ChangePassword("a brand new password")

	res := d.API.Login(alice.Email, driver.DefaultPassword)
	res.ExpectStatus(http.StatusUnauthorized)
	res.ExpectErrorCode("invalid_credentials")
	alice.Login()
}

func TestChangePasswordRejectsAWrongCurrentPassword(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	for name, current := range map[string]string{
		"wrong":          "not the password",
		"outside policy": "short",
	} {
		t.Run(name, func(t *testing.T) {
			res := d.API.ChangePassword(alice.Session.AccessToken, current, "a brand new password")
			res.ExpectStatus(http.StatusUnauthorized)
			res.ExpectErrorCode("invalid_credentials")
		})
	}
	alice.Login() // the password did not change
}

func TestChangePasswordEnforcesThePasswordPolicy(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	for name, next := range map[string]string{
		"7 characters":   strings.Repeat("a", 7),
		"129 characters": strings.Repeat("a", 129),
	} {
		t.Run(name, func(t *testing.T) {
			res := d.API.ChangePassword(alice.Session.AccessToken, alice.Password, next)
			res.ExpectStatus(http.StatusBadRequest)
			res.ExpectErrorCode("validation_error")
			res.ExpectErrorDetail("new_password")
		})
	}
	alice.Refresh() // a rejected change revokes nothing
	alice.Login()   // and keeps the password
}

func TestChangePasswordAcceptsThePolicyBounds(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	alice.ChangePassword(strings.Repeat("a", 8))
	alice = alice.Login()
	alice.ChangePassword(strings.Repeat("b", 128))
	alice.Login()
}

func TestChangePasswordRequiresABearerToken(t *testing.T) {
	t.Parallel()
	d := driver.New(t)

	for _, authorization := range []string{"", "Bearer not-a-jwt"} {
		res := d.API.ChangePasswordWithAuthorization(authorization, driver.DefaultPassword, "a brand new password")
		res.ExpectStatus(http.StatusUnauthorized)
		res.ExpectErrorCode("unauthorized")
	}
}

func TestChangePasswordEndsEverySessionOfTheUser(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	laptop := d.RegisterVerified("alice")
	phone := laptop.Login()
	bob := d.RegisterVerified("bob")

	laptop.ChangePassword("a brand new password")

	for _, s := range []*driver.User{laptop, phone} { // the Sesión that changed it too
		d.RefreshRejected(s.Session.RefreshToken)
	}
	bob.Refresh() // another Usuario's Sesión is unaffected
}

func TestChangePasswordPublishesOneRevocationPerSession(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	laptop := d.RegisterVerified("alice")
	phone := laptop.Login()
	tablet := laptop.Login()
	d.RegisterVerified("bob") // another Usuario's Sesión, which is not revoked
	aliceID := laptop.Me().ID
	tablet.Logout() // already revoked: the change does not publish it again

	laptop.ChangePassword("a brand new password")

	want := []driver.RevokedSession{
		{SessionID: tablet.Session.ID, UserID: aliceID},
		{SessionID: laptop.Session.ID, UserID: aliceID},
		{SessionID: phone.Session.ID, UserID: aliceID},
	}
	got := d.RevokedSessions()
	if len(got) < 1 || got[0] != want[0] || !sameElements(got[1:], want[1:]) {
		t.Fatalf("published %+v, want %+v (the change's in any order)", got, want)
	}
}

// Like after a logout, the access token is checked without going to the
// database (ADR-0004), so it outlives the change until it expires.
func TestTheAccessTokenOutlivesAPasswordChangeUntilItExpires(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	alice.ChangePassword("a brand new password")
	if alice.Me().Username != "alice" {
		t.Fatal("the access token should still act for alice after the change")
	}

	d.H.Clock.Advance(16 * time.Minute)
	res := d.API.Me(alice.Session.AccessToken)
	res.ExpectStatus(http.StatusUnauthorized)
	res.ExpectErrorCode("unauthorized")
}
