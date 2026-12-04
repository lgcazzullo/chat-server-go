package e2e_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/luiscazzullo/chat-server/test/e2e/driver"
)

func TestRegisterAcceptsAndMailsAVerificationToken(t *testing.T) {
	t.Parallel()
	d := driver.New(t)

	res := d.Register("ana@example.com", "ana", "correct horse")

	res.ExpectStatus(http.StatusAccepted)
	if tokens := d.VerificationTokens("ana@example.com"); len(tokens) != 1 {
		t.Fatalf("verification mails = %d, want 1", len(tokens))
	}
}

func TestRegisterWithAnExistingEmailIsIndistinguishableAndWarnsTheOwner(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	first := d.Register("ana@example.com", "ana", "correct horse")

	again := d.Register("ana@example.com", "ana_two", "another password")

	again.ExpectSameAs(first)
	if !d.ReceivedRegistrationNotice("ana@example.com") {
		t.Fatal("owner was not warned about the registration attempt")
	}
	if n := len(d.VerificationTokens("ana@example.com")); n != 1 {
		t.Fatalf("verification mails = %d, want 1 (no second Usuario)", n)
	}
	// No second Usuario was created, so its username is still free.
	d.Register("other@example.com", "ana_two", "correct horse").ExpectStatus(http.StatusAccepted)
}

func TestEmailIsCaseInsensitive(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	d.Register("Ana@X.com", "ana", "correct horse").ExpectStatus(http.StatusAccepted)

	d.Register("ana@x.com", "ana_two", "correct horse").ExpectStatus(http.StatusAccepted)

	if !d.ReceivedRegistrationNotice("ana@x.com") {
		t.Fatal("second registration was not treated as the same email")
	}
	if n := len(d.VerificationTokens("ana@x.com")); n != 1 {
		t.Fatalf("verification mails = %d, want 1", n)
	}
}

func TestRegisterRejectsMalformedUsernames(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	for _, username := range []string{"ab", "abcdefghijklmnopqrstu", "ana-maria", "ana maria", " ana ", "añá", ""} {
		t.Run(username, func(t *testing.T) {
			res := d.Register("ana@example.com", username, "correct horse")

			res.ExpectStatus(http.StatusBadRequest)
			res.ExpectErrorCode("validation_error")
			res.ExpectErrorDetail("username")
		})
	}
}

func TestRegisterRejectsReservedUsernames(t *testing.T) {
	t.Parallel()
	d := driver.New(t)

	res := d.Register("ana@example.com", "Admin", "correct horse")

	res.ExpectStatus(http.StatusBadRequest)
	res.ExpectErrorCode("username_reserved")
}

func TestUsernameIsStoredLowerCaseAndTakenCaseInsensitively(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	d.Register("ana@example.com", "Ana_1", "correct horse").ExpectStatus(http.StatusAccepted)

	res := d.Register("other@example.com", "ana_1", "correct horse")

	res.ExpectStatus(http.StatusConflict)
	res.ExpectErrorCode("username_taken")
}

func TestUsernameTakenIsReportedEvenWithAnExistingEmail(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	d.Register("ana@example.com", "ana", "correct horse").ExpectStatus(http.StatusAccepted)

	res := d.Register("ana@example.com", "ANA", "correct horse")

	res.ExpectStatus(http.StatusConflict)
	res.ExpectErrorCode("username_taken")
}

func TestRegisterRejectsPasswordsOutsideThePolicy(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	for name, password := range map[string]string{
		"7 chars":   "1234567",
		"129 chars": strings.Repeat("x", 129),
	} {
		t.Run(name, func(t *testing.T) {
			res := d.Register("ana@example.com", "ana", password)

			res.ExpectStatus(http.StatusBadRequest)
			res.ExpectErrorCode("validation_error")
			res.ExpectErrorDetail("password")
		})
	}
	// The boundaries themselves are accepted.
	d.Register("eight@example.com", "eight", "12345678").ExpectStatus(http.StatusAccepted)
	d.Register("max@example.com", "max_len", strings.Repeat("x", 128)).ExpectStatus(http.StatusAccepted)
}

func TestRegisterRejectsMalformedEmails(t *testing.T) {
	t.Parallel()
	d := driver.New(t)

	res := d.Register("not-an-email", "ana", "correct horse")

	res.ExpectStatus(http.StatusBadRequest)
	res.ExpectErrorCode("validation_error")
	res.ExpectErrorDetail("email")
}

func TestRegisterRejectsAMalformedBody(t *testing.T) {
	t.Parallel()
	d := driver.New(t)

	res := d.H.PostRaw("/auth/register", []byte(`{"email":`))

	res.ExpectStatus(http.StatusBadRequest)
	res.ExpectErrorCode("validation_error")
}

func TestRegisterSucceedsEvenIfTheVerificationMailFails(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	d.H.Mailer.SetFailing(true)

	d.Register("ana@example.com", "ana", "correct horse").ExpectStatus(http.StatusAccepted)

	// The Usuario exists, so once mail works again a resend reaches it.
	d.H.Mailer.SetFailing(false)
	d.ResendVerification("ana@example.com").ExpectStatus(http.StatusAccepted)
	d.VerifyFromMail("ana@example.com").ExpectStatus(http.StatusNoContent)
}
