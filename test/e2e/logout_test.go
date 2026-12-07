package e2e_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/luiscazzullo/chat-server/test/e2e"
	"github.com/luiscazzullo/chat-server/test/e2e/driver"
)

func TestLogoutEndsTheSession(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	alice.Logout()

	d.RefreshRejected(alice.Session.RefreshToken)
}

func TestLogoutLeavesTheUsersOtherSessionsAlone(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	laptop := d.RegisterVerified("alice")
	phone := laptop.Login()

	laptop.Logout()

	phone.Refresh()
}

func TestLogoutPublishesTheRevocationOnce(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	laptop := d.RegisterVerified("alice")
	laptop.Login() // another Sesión, which is not revoked
	aliceID := laptop.Me().ID

	laptop.Logout()
	laptop.Logout() // the access token still works, but the Sesión is already revoked

	want := []driver.RevokedSession{{SessionID: laptop.Session.ID, UserID: aliceID}}
	if got := d.RevokedSessions(); !slices.Equal(got, want) {
		t.Fatalf("published %+v, want %+v", got, want)
	}
}

func TestLogoutAllEndsEverySessionOfTheUser(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	laptop := d.RegisterVerified("alice")
	phone := laptop.Login()
	tablet := laptop.Login()
	bob := d.RegisterVerified("bob")

	phone.LogoutAll()

	for _, s := range []*driver.User{laptop, phone, tablet} {
		d.RefreshRejected(s.Session.RefreshToken)
	}
	bob.Refresh() // another Usuario's Sesión is unaffected
}

func TestLogoutAllPublishesOneRevocationPerSession(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	laptop := d.RegisterVerified("alice")
	phone := laptop.Login()
	tablet := laptop.Login()
	d.RegisterVerified("bob") // another Usuario's Sesión, which is not revoked
	aliceID := laptop.Me().ID
	tablet.Logout() // already revoked: logout-all does not publish it again

	phone.LogoutAll()

	want := []driver.RevokedSession{
		{SessionID: tablet.Session.ID, UserID: aliceID},
		{SessionID: laptop.Session.ID, UserID: aliceID},
		{SessionID: phone.Session.ID, UserID: aliceID},
	}
	got := d.RevokedSessions()
	if len(got) < 1 || got[0] != want[0] || !sameElements(got[1:], want[1:]) {
		t.Fatalf("published %+v, want %+v (logout-all's in any order)", got, want)
	}
}

func TestLogoutRequiresABearerToken(t *testing.T) {
	t.Parallel()
	d := driver.New(t)

	for name, logout := range map[string]func(string) *e2e.Response{
		"logout":     d.API.LogoutWithAuthorization,
		"logout-all": d.API.LogoutAllWithAuthorization,
	} {
		t.Run(name, func(t *testing.T) {
			for _, authorization := range []string{"", "Bearer not-a-jwt"} {
				res := logout(authorization)
				res.ExpectStatus(http.StatusUnauthorized)
				res.ExpectErrorCode("unauthorized")
			}
		})
	}
}

// The access token is checked without going to the database (ADR-0004), so
// it outlives its Sesión until it expires, at most 15 minutes later. The spec
// accepts this; sockets attached to the Sesión close via SessionRevoked.
func TestTheAccessTokenOutlivesALogoutUntilItExpires(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	alice.Logout()
	if alice.Me().Username != "alice" {
		t.Fatal("the access token should still act for alice after logout")
	}

	d.H.Clock.Advance(16 * time.Minute)
	res := d.API.Me(alice.Session.AccessToken)
	res.ExpectStatus(http.StatusUnauthorized)
	res.ExpectErrorCode("unauthorized")
}

func sameElements(a, b []driver.RevokedSession) bool {
	byID := func(x, y driver.RevokedSession) int { return strings.Compare(x.SessionID, y.SessionID) }
	a, b = slices.Clone(a), slices.Clone(b)
	slices.SortFunc(a, byID)
	slices.SortFunc(b, byID)
	return slices.Equal(a, b)
}
