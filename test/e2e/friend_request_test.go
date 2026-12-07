package e2e_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/luiscazzullo/chat-server/test/e2e/driver"
)

func TestUserSendsAFriendRequest(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")

	got := alice.SendFriendRequest(bob)

	if got.ID == "" {
		t.Fatalf("request has no id: %+v", got)
	}
	want := driver.PublicProfile{ID: bob.Me().ID, Username: "bob"}
	if got.To != want || got.Status != "pending" {
		t.Fatalf("request = %+v, want pending to %+v", got, want)
	}
	if !got.CreatedAt.Equal(d.H.Clock.Now().Truncate(time.Microsecond)) {
		t.Fatalf("created_at = %v, want %v", got.CreatedAt, d.H.Clock.Now())
	}
}

// For Amistad an unverified Usuario does not exist, and the response must not
// tell the two apart (ADR-0006).
func TestFriendRequestToAnUnknownOrUnverifiedUsuarioIsNotFound(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	d.Register("bob@example.com", "bob", driver.DefaultPassword)
	unverifiedBob := alice.Lookup("bob").ID

	toUnverified := d.API.SendFriendRequest(alice.Session.AccessToken, unverifiedBob)
	toUnknown := d.API.SendFriendRequest(alice.Session.AccessToken, "01900000-0000-7000-8000-000000000000")

	toUnknown.ExpectStatus(http.StatusNotFound)
	toUnknown.ExpectErrorCode("not_found")
	toUnverified.ExpectSameAs(toUnknown)
}

func TestFriendRequestToYourselfOrAMalformedIDIsInvalid(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	for name, userID := range map[string]string{
		"yourself":  alice.Me().ID,
		"malformed": "not-a-uuid",
		"empty":     "",
	} {
		t.Run(name, func(t *testing.T) {
			res := d.API.SendFriendRequest(alice.Session.AccessToken, userID)

			res.ExpectStatus(http.StatusBadRequest)
			res.ExpectErrorCode("validation_error")
			res.ExpectErrorDetail("user_id")
		})
	}
}

// A Solicitud is only the request: text sent along with it is not taken, so
// it cannot be used to write to someone who has not consented (spec story 8).
func TestFriendRequestCarriesNoText(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")

	res := d.API.SendFriendRequestWithAuthorization("Bearer "+alice.Session.AccessToken, map[string]string{
		"user_id": bob.Me().ID,
		"message": "hola, soy alice",
		"text":    "hola, soy alice",
	})

	res.ExpectStatus(http.StatusCreated)
	var body map[string]any
	if err := json.Unmarshal(res.Body, &body); err != nil {
		t.Fatalf("decode: %v; body: %s", err, res.Body)
	}
	for _, key := range []string{"id", "to", "status", "created_at"} {
		if _, ok := body[key]; !ok {
			t.Fatalf("body = %s, want %q", res.Body, key)
		}
	}
	if len(body) != 4 || strings.Contains(string(res.Body), "hola") {
		t.Fatalf("body = %s, want exactly id, to, status and created_at", res.Body)
	}
}

func TestFriendRequestRequiresAValidBearer(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	body := map[string]string{"user_id": bob.Me().ID}

	for name, authorization := range map[string]string{
		"no header":     "",
		"other scheme":  "Basic " + alice.Session.AccessToken,
		"garbage token": "Bearer not-a-jwt",
	} {
		t.Run(name, func(t *testing.T) {
			res := d.API.SendFriendRequestWithAuthorization(authorization, body)

			res.ExpectStatus(http.StatusUnauthorized)
			res.ExpectErrorCode("unauthorized")
		})
	}
}

func TestFriendRequestRejectsAnExpiredAccessToken(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	bobID := bob.Me().ID

	d.H.Clock.Advance(16 * time.Minute)
	res := d.API.SendFriendRequest(alice.Session.AccessToken, bobID)

	res.ExpectStatus(http.StatusUnauthorized)
	res.ExpectErrorCode("unauthorized")
}
