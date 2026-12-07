package e2e_test

import (
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/luiscazzullo/chat-server/test/e2e/driver"
)

func TestRefreshKeepsTheSessionAliveBeyondTheAccessToken(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	login := alice.Session

	d.H.Clock.Advance(14 * time.Minute)
	alice.Refresh()
	d.H.Clock.Advance(2 * time.Minute) // 16 min after login: the first access token expired

	if alice.Session.AccessToken == login.AccessToken || alice.Session.RefreshToken == login.RefreshToken {
		t.Fatal("refresh should hand out a new access token and a new refresh token")
	}
	if alice.Me().Username != "alice" {
		t.Fatal("the refreshed access token should act for alice")
	}
}

func TestARedeemedRefreshTokenStopsWorking(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	redeemed := alice.Session.RefreshToken
	alice.Refresh()

	d.RefreshRejected(redeemed)
}

func TestAnUnknownRefreshTokenIsRejected(t *testing.T) {
	t.Parallel()
	d := driver.New(t)

	for name, token := range map[string]string{
		"unknown": "bm90LWEtcmVhbC1yZWZyZXNoLXRva2VuLWF0LWFsbC0xMjM",
		"empty":   "",
	} {
		t.Run(name, func(t *testing.T) {
			d.RefreshRejected(token)
		})
	}
}

func TestARefreshTokenExpiresAfter30DaysUnused(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	d.H.Clock.Advance(30 * 24 * time.Hour)
	d.RefreshRejected(alice.Session.RefreshToken)
}

func TestEachRefreshRestartsThe30DayWindow(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	d.H.Clock.Advance(29 * 24 * time.Hour)
	alice.Refresh()
	d.H.Clock.Advance(29 * 24 * time.Hour) // 58 days after login, 29 since the last use
	alice.Refresh()
}

func TestReusingARefreshTokenRevokesItsSession(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	laptop := d.RegisterVerified("alice")
	phone := laptop.Login()
	stolen := laptop.Session.RefreshToken
	laptop.Refresh() // the legitimate client rotates first

	d.RefreshRejected(stolen)
	d.RefreshRejected(laptop.Session.RefreshToken) // the reuse revoked the whole Sesión
	phone.Refresh()                                // another Sesión of the same Usuario is unaffected
}

func TestRevocationByReuseIsPublishedOnce(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	laptop := d.RegisterVerified("alice")
	laptop.Login() // another Sesión, which is not revoked
	stolen := laptop.Session.RefreshToken
	laptop.Refresh()
	if got := d.RevokedSessions(); len(got) != 0 {
		t.Fatalf("a plain refresh published %+v, want nothing", got)
	}

	d.RefreshRejected(stolen)
	d.RefreshRejected(stolen) // the Sesión is already revoked

	want := []driver.RevokedSession{{SessionID: laptop.Session.ID, UserID: laptop.Me().ID}}
	if got := d.RevokedSessions(); !slices.Equal(got, want) {
		t.Fatalf("published %+v, want %+v", got, want)
	}
}

func TestConcurrentRedemptionsOfOneRefreshTokenSucceedAtMostOnce(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	const attempts = 10
	statuses := make(chan int, attempts)
	var wg sync.WaitGroup
	for range attempts {
		wg.Go(func() { statuses <- d.API.Refresh(alice.Session.RefreshToken).Status })
	}
	wg.Wait()
	close(statuses)

	succeeded := 0
	for status := range statuses {
		if status == http.StatusOK {
			succeeded++
		} else if status != http.StatusUnauthorized {
			t.Errorf("status = %d, want 200 or 401", status)
		}
	}
	if succeeded > 1 {
		t.Fatalf("%d of %d concurrent redemptions succeeded, want at most 1", succeeded, attempts)
	}
}
