package e2e_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/luiscazzullo/chat-server/test/e2e/driver"
)

func TestUserResolvesAnotherByUsername(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")

	got := alice.Lookup("bob")

	want := driver.PublicProfile{ID: bob.Me().ID, Username: "bob"}
	if got != want {
		t.Fatalf("lookup = %+v, want %+v", got, want)
	}
}

func TestLookupIgnoresCase(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")

	got := alice.Lookup("BoB")

	want := driver.PublicProfile{ID: bob.Me().ID, Username: "bob"}
	if got != want {
		t.Fatalf("lookup = %+v, want %+v", got, want)
	}
}

func TestLookupNeverExposesTheEmail(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	d.RegisterVerified("bob")

	res := d.API.Lookup(alice.Session.AccessToken, "bob")

	res.ExpectStatus(http.StatusOK)
	var body map[string]any
	if err := json.Unmarshal(res.Body, &body); err != nil {
		t.Fatalf("decode: %v; body: %s", err, res.Body)
	}
	if len(body) != 2 || body["id"] == nil || body["username"] == nil {
		t.Fatalf("body = %s, want exactly id and username", res.Body)
	}
	if strings.Contains(string(res.Body), "@") {
		t.Fatalf("body = %s, want no email", res.Body)
	}
}

// Anyone registered is resolvable, even before verifying the email: the
// Username is already public, since registering it again answers username_taken.
func TestLookupResolvesAnUnverifiedUsuario(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	d.Register("bob@example.com", "bob", driver.DefaultPassword)

	got := alice.Lookup("bob")

	if got.ID == "" || got.Username != "bob" {
		t.Fatalf("lookup = %+v, want bob with an id", got)
	}
}

func TestLookupOfAnUnknownUsernameIsNotFound(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	// No Usuario can have a malformed or reserved Username, so those are
	// just as unknown.
	for name, username := range map[string]string{
		"unregistered": "nobody",
		"too short":    "ab",
		"bad charset":  "bob!",
		"reserved":     "admin",
	} {
		t.Run(name, func(t *testing.T) {
			res := d.API.Lookup(alice.Session.AccessToken, username)

			res.ExpectStatus(http.StatusNotFound)
			res.ExpectErrorCode("not_found")
		})
	}
}

func TestLookupRequiresAValidBearer(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	for name, authorization := range map[string]string{
		"no header":     "",
		"other scheme":  "Basic " + alice.Session.AccessToken,
		"garbage token": "Bearer not-a-jwt",
	} {
		t.Run(name, func(t *testing.T) {
			res := d.API.LookupWithAuthorization(authorization, "alice")

			res.ExpectStatus(http.StatusUnauthorized)
			res.ExpectErrorCode("unauthorized")
		})
	}
}

func TestLookupRejectsAnExpiredAccessToken(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	d.H.Clock.Advance(16 * time.Minute)
	res := d.API.Lookup(alice.Session.AccessToken, "alice")

	res.ExpectStatus(http.StatusUnauthorized)
	res.ExpectErrorCode("unauthorized")
}
