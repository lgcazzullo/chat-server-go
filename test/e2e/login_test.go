package e2e_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/luiscazzullo/chat-server/test/e2e/driver"
)

func TestVerifiedUsuarioLogsInAndSeesTheirProfile(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	me := alice.Me()

	if me.ID == "" || me.Username != "alice" || me.Email != "alice@example.com" {
		t.Fatalf("profile = %+v, want a non-empty id, username alice and email alice@example.com", me)
	}
}

func TestLoginResponseContract(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	d.Register("ana@example.com", "ana", "correct horse")
	d.VerifyFromMail("ana@example.com")

	res := d.API.Login("ana@example.com", "correct horse")

	res.ExpectStatus(http.StatusOK)
	var body struct {
		AccessToken  string  `json:"access_token"`
		RefreshToken string  `json:"refresh_token"`
		TokenType    string  `json:"token_type"`
		ExpiresIn    float64 `json:"expires_in"`
		SessionID    string  `json:"session_id"`
	}
	if err := json.Unmarshal(res.Body, &body); err != nil {
		t.Fatalf("decode: %v; body: %s", err, res.Body)
	}
	if body.TokenType != "Bearer" || body.ExpiresIn != 900 {
		t.Fatalf("token_type = %q, expires_in = %v; want Bearer and 900 (15 min)", body.TokenType, body.ExpiresIn)
	}
	if body.AccessToken == "" || body.RefreshToken == "" {
		t.Fatalf("missing tokens; body: %s", res.Body)
	}
	if _, err := uuid.Parse(body.SessionID); err != nil {
		t.Fatalf("session_id %q is not a UUID; body: %s", body.SessionID, res.Body)
	}
}

func TestLoginIgnoresEmailCase(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	d.RegisterVerified("alice")

	d.Login("ALICE@Example.COM", driver.DefaultPassword).Me()
}

func TestFailedLoginsAreIndistinguishable(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	d.RegisterVerified("alice")
	d.Register("unverified@example.com", "bob", driver.DefaultPassword)

	wrongPassword := d.API.Login("alice@example.com", "not the password")
	unknownEmail := d.API.Login("nobody@example.com", driver.DefaultPassword)
	unverified := d.API.Login("unverified@example.com", driver.DefaultPassword)
	// No account can have a password outside the policy, so it is rejected
	// without hashing, with the same response.
	tooLong := d.API.Login("alice@example.com", strings.Repeat("x", 129))

	wrongPassword.ExpectStatus(http.StatusUnauthorized)
	wrongPassword.ExpectErrorCode("invalid_credentials")
	unknownEmail.ExpectSameAs(wrongPassword)
	unverified.ExpectSameAs(wrongPassword)
	tooLong.ExpectSameAs(wrongPassword)
}

func TestLoginRejectsAMalformedEmail(t *testing.T) {
	t.Parallel()
	d := driver.New(t)

	res := d.API.Login("not-an-email", driver.DefaultPassword)

	res.ExpectStatus(http.StatusBadRequest)
	res.ExpectErrorCode("validation_error")
	res.ExpectErrorDetail("email")
}

func TestEachLoginStartsAnIndependentSession(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	laptop := d.RegisterVerified("alice")

	phone := laptop.Login()

	if phone.Session.ID == laptop.Session.ID {
		t.Fatalf("both logins got session_id %s, want distinct", phone.Session.ID)
	}
	if laptop.Me().ID != phone.Me().ID {
		t.Fatal("both Sesiones should act for the same Usuario")
	}
}

func TestMeRequiresAValidBearer(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	for name, authorization := range map[string]string{
		"no header":         "",
		"no scheme":         alice.Session.AccessToken,
		"other scheme":      "Basic " + alice.Session.AccessToken,
		"empty token":       "Bearer ",
		"garbage token":     "Bearer not-a-jwt",
		"tampered token":    "Bearer " + alice.Session.AccessToken + "x",
		"refresh as access": "Bearer " + alice.Session.RefreshToken,
	} {
		t.Run(name, func(t *testing.T) {
			res := d.API.MeWithAuthorization(authorization)

			res.ExpectStatus(http.StatusUnauthorized)
			res.ExpectErrorCode("unauthorized")
		})
	}
}

func TestAccessTokenExpiresAfter15Minutes(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	d.H.Clock.Advance(14 * time.Minute)
	alice.Me()

	d.H.Clock.Advance(2 * time.Minute) // 16 min after login
	res := d.API.Me(alice.Session.AccessToken)
	res.ExpectStatus(http.StatusUnauthorized)
	res.ExpectErrorCode("unauthorized")
}

func TestMeResponseContract(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	res := d.API.Me(alice.Session.AccessToken)

	res.ExpectStatus(http.StatusOK)
	var body map[string]any
	if err := json.Unmarshal(res.Body, &body); err != nil {
		t.Fatalf("decode: %v; body: %s", err, res.Body)
	}
	if len(body) != 3 {
		t.Fatalf("body has keys %v, want exactly id, username, email", body)
	}
	if _, err := uuid.Parse(body["id"].(string)); err != nil {
		t.Fatalf("id is not a UUID; body: %s", res.Body)
	}
	res.ExpectJSONField("username", "alice")
	res.ExpectJSONField("email", "alice@example.com")
}
