package e2e_test

import (
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/luiscazzullo/chat-server/test/e2e"
	"github.com/luiscazzullo/chat-server/test/e2e/driver"
)

// Cancelling closes the Solicitud for both of its Usuarios (spec story 14).
func TestTheSenderCancelsAPendingRequest(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	req := alice.SendFriendRequest(bob)

	alice.Cancel(req)

	if got := alice.Outgoing(); len(got) != 0 {
		t.Fatalf("alice's outgoing = %+v, want none", got)
	}
	if got := bob.Incoming(); len(got) != 0 {
		t.Fatalf("bob's incoming = %+v, want none", got)
	}
}

// The sender may cancel a Solicitud rejected in silence, since to them it is
// pending, and then request again: the recipient gets a new Solicitud
// (spec stories 14 and 15; ADR-0006, cancelling erases the rejection).
func TestCancellingARejectedRequestLetsTheSenderRequestAgain(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	first := alice.SendFriendRequest(bob)
	bob.Reject(first)

	alice.Cancel(first)

	if got := alice.Outgoing(); len(got) != 0 {
		t.Fatalf("alice's outgoing = %+v, want none", got)
	}
	again := alice.SendFriendRequest(bob)
	if again.ID == first.ID {
		t.Fatalf("the new request reuses the cancelled one's id %s", first.ID)
	}
	if got := bob.Incoming(); len(got) != 1 || got[0].ID != again.ID {
		t.Fatalf("bob's incoming = %+v, want only the new request %s", got, again.ID)
	}
}

// Only the sender may cancel; to anyone else the Solicitud does not exist,
// so nothing is revealed about it (spec story 13).
func TestOnlyTheSenderCanCancelARequest(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	carol := d.RegisterVerified("carol")
	req := alice.SendFriendRequest(bob)
	unknown := d.API.CancelFriendRequest(carol.Session.AccessToken, "01900000-0000-7000-8000-000000000000")
	unknown.ExpectStatus(http.StatusNotFound)
	unknown.ExpectErrorCode("not_found")

	for name, u := range map[string]*driver.User{"the recipient": bob, "a third party": carol} {
		t.Run(name, func(t *testing.T) {
			res := d.API.CancelFriendRequest(u.Session.AccessToken, req.ID)

			res.ExpectSameAs(unknown)
		})
	}
	// Neither attempt closed it: its recipient can still accept it.
	bob.Accept(req)
}

// Cancelling closes the Solicitud, so it is no longer there to cancel.
func TestCancellingTheSameRequestTwiceIsNotFound(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	req := alice.SendFriendRequest(bob)
	alice.Cancel(req)

	res := d.API.CancelFriendRequest(alice.Session.AccessToken, req.ID)

	res.ExpectStatus(http.StatusNotFound)
	res.ExpectErrorCode("not_found")
}

func TestCancellingAMalformedRequestIDIsNotFound(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	res := d.API.CancelFriendRequest(alice.Session.AccessToken, "not-a-uuid")

	res.ExpectStatus(http.StatusNotFound)
	res.ExpectErrorCode("not_found")
}

func TestCancelRequiresAValidBearer(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	req := alice.SendFriendRequest(bob)

	res := d.H.DeleteWithAuthorization("/friend-requests/"+req.ID, "")

	res.ExpectStatus(http.StatusUnauthorized)
	res.ExpectErrorCode("unauthorized")
}

// acceptCancelRounds is how many times the race is run; each round starts
// cancel acceptCancelStagger later than the one before.
const (
	acceptCancelRounds  = 20
	acceptCancelStagger = 100 * time.Microsecond
)

// When the recipient accepts while the sender cancels, exactly one wins and
// the other is not found; the pair ends either friends with no Solicitud or
// with neither (spec story 28).
func TestAcceptingAndCancellingAtOnceHasOneWinner(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob0")

	for round := range acceptCancelRounds {
		req := alice.SendFriendRequest(bob)
		var accept, cancel *e2e.Response
		var wg sync.WaitGroup
		wg.Go(func() { accept = d.API.AcceptFriendRequest(bob.Session.AccessToken, req.ID) })
		wg.Go(func() {
			// Accept does more work before taking the lock, so starting cancel
			// at the same moment always lets it win; staggering it sweeps the
			// window where the two overlap.
			time.Sleep(time.Duration(round) * acceptCancelStagger)
			cancel = d.API.CancelFriendRequest(alice.Session.AccessToken, req.ID)
		})
		wg.Wait()

		if len(alice.Outgoing()) != 0 || len(bob.Incoming()) != 0 {
			t.Fatalf("round %d: the request is still open after accept and cancel", round)
		}
		friends := len(bob.Friends()) == 1
		switch {
		case accept.Status == http.StatusOK && cancel.Status == http.StatusNotFound:
			if !friends {
				t.Fatalf("round %d: accept won but they are not friends", round)
			}
			cancel.ExpectErrorCode("not_found")
			// They can no longer request each other: race with someone new.
			bob = d.RegisterVerified(fmt.Sprintf("bob%d", round+1))
		case cancel.Status == http.StatusNoContent && accept.Status == http.StatusNotFound:
			if friends {
				t.Fatalf("round %d: cancel won but they are friends", round)
			}
			accept.ExpectErrorCode("not_found")
		default:
			t.Fatalf("round %d: accept = %d, cancel = %d; want exactly one to win and the other 404", round, accept.Status, cancel.Status)
		}
	}
}
