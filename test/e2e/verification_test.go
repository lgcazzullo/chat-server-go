package e2e_test

import (
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/luiscazzullo/chat-server/test/e2e/driver"
)

func TestVerificationTokenWorksOnce(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	d.Register("ana@example.com", "ana", "correct horse").ExpectStatus(http.StatusAccepted)

	d.VerifyFromMail("ana@example.com").ExpectStatus(http.StatusNoContent)

	reused := d.VerifyFromMail("ana@example.com")
	reused.ExpectStatus(http.StatusBadRequest)
	reused.ExpectErrorCode("invalid_token")
}

func TestVerificationTokenExpiresAfter24Hours(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	d.Register("ana@example.com", "ana", "correct horse").ExpectStatus(http.StatusAccepted)

	d.H.Clock.Advance(25 * time.Hour)

	res := d.VerifyFromMail("ana@example.com")
	res.ExpectStatus(http.StatusBadRequest)
	res.ExpectErrorCode("invalid_token")
}

func TestVerificationTokenIsValidJustBefore24Hours(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	d.Register("ana@example.com", "ana", "correct horse").ExpectStatus(http.StatusAccepted)

	d.H.Clock.Advance(23 * time.Hour)

	d.VerifyFromMail("ana@example.com").ExpectStatus(http.StatusNoContent)
}

func TestUnknownVerificationTokenIsRejected(t *testing.T) {
	t.Parallel()
	d := driver.New(t)

	for _, token := range []string{"not-a-real-token", ""} {
		res := d.VerifyEmail(token)
		res.ExpectStatus(http.StatusBadRequest)
		res.ExpectErrorCode("invalid_token")
	}
}

func TestResendVerificationIsIndistinguishableForUnknownEmails(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	d.Register("ana@example.com", "ana", "correct horse").ExpectStatus(http.StatusAccepted)

	known := d.ResendVerification("ana@example.com")
	unknown := d.ResendVerification("nobody@example.com")

	known.ExpectStatus(http.StatusAccepted)
	unknown.ExpectSameAs(known)
	if n := len(d.VerificationTokens("nobody@example.com")); n != 0 {
		t.Fatalf("mails to unknown email = %d, want 0", n)
	}
}

func TestResendVerificationInvalidatesEarlierTokens(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	d.Register("ana@example.com", "ana", "correct horse").ExpectStatus(http.StatusAccepted)

	d.ResendVerification("Ana@Example.com").ExpectStatus(http.StatusAccepted)

	tokens := d.VerificationTokens("ana@example.com")
	if len(tokens) != 2 {
		t.Fatalf("verification mails = %d, want 2", len(tokens))
	}
	stale := d.VerifyEmail(tokens[0])
	stale.ExpectStatus(http.StatusBadRequest)
	stale.ExpectErrorCode("invalid_token")
	d.VerifyEmail(tokens[1]).ExpectStatus(http.StatusNoContent)
}

func TestResendForAVerifiedEmailSendsNothing(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	d.Register("ana@example.com", "ana", "correct horse").ExpectStatus(http.StatusAccepted)
	d.VerifyFromMail("ana@example.com").ExpectStatus(http.StatusNoContent)

	d.ResendVerification("ana@example.com").ExpectStatus(http.StatusAccepted)

	if n := len(d.VerificationTokens("ana@example.com")); n != 1 {
		t.Fatalf("verification mails = %d, want 1", n)
	}
}

func TestResendAfterExpiryGivesAWorkingToken(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	d.Register("ana@example.com", "ana", "correct horse").ExpectStatus(http.StatusAccepted)
	d.H.Clock.Advance(25 * time.Hour)

	d.ResendVerification("ana@example.com").ExpectStatus(http.StatusAccepted)

	d.VerifyFromMail("ana@example.com").ExpectStatus(http.StatusNoContent)
}

func TestResendVerificationRejectsAMalformedEmail(t *testing.T) {
	t.Parallel()
	d := driver.New(t)

	res := d.ResendVerification("not-an-email")

	res.ExpectStatus(http.StatusBadRequest)
	res.ExpectErrorCode("validation_error")
	res.ExpectErrorDetail("email")
}

func TestResendSucceedsEvenIfTheMailFails(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	d.Register("ana@example.com", "ana", "correct horse").ExpectStatus(http.StatusAccepted)
	d.H.Mailer.SetFailing(true)

	d.ResendVerification("ana@example.com").ExpectStatus(http.StatusAccepted)
}

func TestConcurrentResendsLeaveOnlyOneWorkingToken(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	d.Register("ana@example.com", "ana", "correct horse").ExpectStatus(http.StatusAccepted)

	const n = 10
	var wg sync.WaitGroup
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d.ResendVerification("ana@example.com")
		}()
	}
	wg.Wait()

	working := 0
	for _, token := range d.VerificationTokens("ana@example.com") {
		if d.VerifyEmail(token).Status == http.StatusNoContent {
			working++
		}
	}
	if working != 1 {
		t.Fatalf("working verification tokens = %d, want 1", working)
	}
}
