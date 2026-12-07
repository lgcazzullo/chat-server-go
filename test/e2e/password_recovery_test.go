package e2e_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/luiscazzullo/chat-server/test/e2e/driver"
)

func TestForgotPasswordIsIndistinguishableForUnknownEmails(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	d.RegisterVerified("alice")

	known := d.API.ForgotPassword("alice@example.com")
	unknown := d.API.ForgotPassword("nobody@example.com")

	known.ExpectStatus(http.StatusAccepted)
	unknown.ExpectSameAs(known)
	if n := len(d.RecoveryTokens("alice@example.com")); n != 1 {
		t.Fatalf("recovery mails to alice = %d, want 1", n)
	}
	if n := len(d.RecoveryTokens("nobody@example.com")); n != 0 {
		t.Fatalf("recovery mails to unknown email = %d, want 0", n)
	}
}

func TestResetPasswordReplacesTheOldOneForLogin(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	d.ForgotPassword(alice.Email)
	d.ResetFromMail(alice.Email, "a brand new password")

	res := d.API.Login(alice.Email, driver.DefaultPassword)
	res.ExpectStatus(http.StatusUnauthorized)
	res.ExpectErrorCode("invalid_credentials")
	d.Login(alice.Email, "a brand new password")
}

func TestRecoveryTokenWorksOnce(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	d.ForgotPassword(alice.Email)
	d.ResetFromMail(alice.Email, "a brand new password")

	res := d.API.ResetPassword(d.LatestRecoveryToken(alice.Email), "yet another password")

	res.ExpectStatus(http.StatusBadRequest)
	res.ExpectErrorCode("invalid_token")
	d.Login(alice.Email, "a brand new password")
}

func TestRecoveryTokenExpiresAfterOneHour(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	d.ForgotPassword(alice.Email)

	d.H.Clock.Advance(61 * time.Minute)

	res := d.API.ResetPassword(d.LatestRecoveryToken(alice.Email), "a brand new password")
	res.ExpectStatus(http.StatusBadRequest)
	res.ExpectErrorCode("invalid_token")
	alice.Login() // the password did not change
}

func TestRecoveryTokenIsValidJustBeforeOneHour(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	d.ForgotPassword(alice.Email)

	d.H.Clock.Advance(59 * time.Minute)

	d.ResetFromMail(alice.Email, "a brand new password")
}

func TestForgotPasswordInvalidatesEarlierRecoveryTokens(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	d.ForgotPassword(alice.Email)
	d.ForgotPassword("Alice@Example.com")

	tokens := d.RecoveryTokens(alice.Email)
	if len(tokens) != 2 {
		t.Fatalf("recovery mails = %d, want 2", len(tokens))
	}
	stale := d.API.ResetPassword(tokens[0], "a brand new password")
	stale.ExpectStatus(http.StatusBadRequest)
	stale.ExpectErrorCode("invalid_token")
	d.API.ResetPassword(tokens[1], "a brand new password").ExpectStatus(http.StatusNoContent)
}

func TestForgotPasswordDoesNotInvalidateTheVerificationToken(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	d.Register("ana@example.com", "ana", driver.DefaultPassword)

	d.ForgotPassword("ana@example.com")

	d.VerifyFromMail("ana@example.com")
}

func TestUnknownRecoveryTokenIsRejected(t *testing.T) {
	t.Parallel()
	d := driver.New(t)

	for _, token := range []string{"not-a-real-token", ""} {
		res := d.API.ResetPassword(token, "a brand new password")
		res.ExpectStatus(http.StatusBadRequest)
		res.ExpectErrorCode("invalid_token")
	}
}

func TestAVerificationTokenIsNotARecoveryToken(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	d.Register("ana@example.com", "ana", driver.DefaultPassword)

	res := d.API.ResetPassword(d.LatestVerificationToken("ana@example.com"), "a brand new password")

	res.ExpectStatus(http.StatusBadRequest)
	res.ExpectErrorCode("invalid_token")
}

func TestResetPasswordEnforcesThePasswordPolicy(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	d.ForgotPassword(alice.Email)
	token := d.LatestRecoveryToken(alice.Email)

	for name, next := range map[string]string{
		"7 characters":   strings.Repeat("a", 7),
		"129 characters": strings.Repeat("a", 129),
	} {
		t.Run(name, func(t *testing.T) {
			res := d.API.ResetPassword(token, next)
			res.ExpectStatus(http.StatusBadRequest)
			res.ExpectErrorCode("validation_error")
			res.ExpectErrorDetail("new_password")
		})
	}
	alice.Refresh()                                                                       // a rejected reset revokes nothing
	alice.Login()                                                                         // keeps the password
	d.API.ResetPassword(token, strings.Repeat("a", 8)).ExpectStatus(http.StatusNoContent) // nor burns the token
}

func TestForgotPasswordRejectsAMalformedEmail(t *testing.T) {
	t.Parallel()
	d := driver.New(t)

	res := d.API.ForgotPassword("not-an-email")

	res.ExpectStatus(http.StatusBadRequest)
	res.ExpectErrorCode("validation_error")
	res.ExpectErrorDetail("email")
}

func TestForgotPasswordSucceedsEvenIfTheMailFails(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	d.RegisterVerified("alice")
	d.H.Mailer.SetFailing(true)

	d.ForgotPassword("alice@example.com")
}

func TestResetPasswordEndsEverySessionOfTheUser(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	laptop := d.RegisterVerified("alice")
	phone := laptop.Login()
	bob := d.RegisterVerified("bob")

	d.ForgotPassword(laptop.Email)
	d.ResetFromMail(laptop.Email, "a brand new password")

	for _, s := range []*driver.User{laptop, phone} {
		d.RefreshRejected(s.Session.RefreshToken)
	}
	bob.Refresh() // another Usuario's Sesión is unaffected
}

func TestResetPasswordPublishesOneRevocationPerSession(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	laptop := d.RegisterVerified("alice")
	phone := laptop.Login()
	tablet := laptop.Login()
	d.RegisterVerified("bob") // another Usuario's Sesión, which is not revoked
	aliceID := laptop.Me().ID
	tablet.Logout() // already revoked: the reset does not publish it again

	d.ForgotPassword(laptop.Email)
	d.ResetFromMail(laptop.Email, "a brand new password")

	want := []driver.RevokedSession{
		{SessionID: tablet.Session.ID, UserID: aliceID},
		{SessionID: laptop.Session.ID, UserID: aliceID},
		{SessionID: phone.Session.ID, UserID: aliceID},
	}
	got := d.RevokedSessions()
	if len(got) < 1 || got[0] != want[0] || !sameElements(got[1:], want[1:]) {
		t.Fatalf("published %+v, want %+v (the reset's in any order)", got, want)
	}
}

func TestResetPasswordVerifiesAnUnverifiedEmail(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	d.Register("ana@example.com", "ana", driver.DefaultPassword)

	d.ForgotPassword("ana@example.com")
	d.ResetFromMail("ana@example.com", "a brand new password")

	d.Login("ana@example.com", "a brand new password")
}
