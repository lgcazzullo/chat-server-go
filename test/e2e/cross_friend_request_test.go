package e2e_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/luiscazzullo/chat-server/test/e2e"
	"github.com/luiscazzullo/chat-server/test/e2e/driver"
)

// Sending again a Solicitud that is already open answers it, so a client's
// retry does no harm (spec story 5).
func TestResendingAPendingRequestAnswersTheSameOne(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	first := alice.SendFriendRequest(bob)
	d.H.Clock.Advance(5 * time.Minute)

	again := alice.ResendFriendRequest(bob)

	if again != first {
		t.Fatalf("resend = %+v, want the open request %+v", again, first)
	}
	if got := alice.Outgoing(); len(got) != 1 || got[0] != first {
		t.Fatalf("alice's outgoing = %+v, want only %+v", got, first)
	}
	if got := bob.Incoming(); len(got) != 1 || got[0].ID != first.ID {
		t.Fatalf("bob's incoming = %+v, want only %s", got, first.ID)
	}
}

// A Solicitud rejected in silence is resent exactly as a pending one, so the
// sender cannot tell (spec story 5; Rechazo silencioso, ADR-0006).
func TestResendingARejectedRequestLooksLikeResendingAPendingOne(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	req := alice.SendFriendRequest(bob)
	bobID := bob.Me().ID
	pending := d.API.SendFriendRequest(alice.Session.AccessToken, bobID)
	bob.Reject(req)
	d.H.Clock.Advance(5 * time.Minute)

	rejected := d.API.SendFriendRequest(alice.Session.AccessToken, bobID)

	rejected.ExpectSameAs(pending)
	if got := alice.ResendFriendRequest(bob); got != req {
		t.Fatalf("resend = %+v, want the open request %+v", got, req)
	}
	if got := bob.Incoming(); len(got) != 0 {
		t.Fatalf("bob's incoming = %+v, want none: they rejected it", got)
	}
}

// Requesting someone who already requested you forms the Amistad at once,
// with no Solicitud left open in the pair (spec story 6; ADR-0006).
func TestRequestingBackAPendingRequestFormsTheFriendship(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	alice.SendFriendRequest(bob)
	d.H.Clock.Advance(5 * time.Minute)

	got := bob.RequestBack(alice)

	expectCrossFormed(t, d, got, alice, bob)
}

// Whoever rejected a Solicitud and changed their mind forms the Amistad by
// requesting its sender: the rejected Solicitud counts as crossed (spec
// story 7; ADR-0006).
func TestRequestingBackARejectedRequestFormsTheFriendship(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	bob.Reject(alice.SendFriendRequest(bob))
	d.H.Clock.Advance(5 * time.Minute)

	got := bob.RequestBack(alice)

	expectCrossFormed(t, d, got, alice, bob)
}

// crossRaceRounds is how many pairs request each other at once.
const crossRaceRounds = 20

// Two Usuarios requesting each other at the same time always end with one
// Amistad and no Solicitud open, and neither call fails (spec story 27).
func TestRequestingEachOtherAtOnceFormsOneFriendship(t *testing.T) {
	t.Parallel()
	d := driver.New(t)

	for round := range crossRaceRounds {
		alice := d.RegisterVerified(fmt.Sprintf("alice%d", round))
		bob := d.RegisterVerified(fmt.Sprintf("bob%d", round))
		aliceID, bobID := alice.Me().ID, bob.Me().ID
		var fromAlice, fromBob *e2e.Response
		var wg sync.WaitGroup
		wg.Go(func() { fromAlice = d.API.SendFriendRequest(alice.Session.AccessToken, bobID) })
		wg.Go(func() { fromBob = d.API.SendFriendRequest(bob.Session.AccessToken, aliceID) })
		wg.Wait()

		// One creates the Solicitud and the other crosses it, in either order.
		created, crossed := fromAlice, fromBob
		if fromAlice.Status != http.StatusCreated {
			created, crossed = fromBob, fromAlice
		}
		if created.Status != http.StatusCreated || crossed.Status != http.StatusOK {
			t.Fatalf("round %d: alice got %d %s, bob got %d %s; want one 201 and one 200",
				round, fromAlice.Status, fromAlice.Body, fromBob.Status, fromBob.Body)
		}
		crossedBy, other := bobID, aliceID
		if crossed == fromAlice {
			crossedBy, other = aliceID, bobID
		}
		var formed driver.Friendship
		if err := json.Unmarshal(crossed.Body, &formed); err != nil || formed.User.ID != other || formed.Since.IsZero() {
			t.Fatalf("round %d: %s's 200 = %s, want the friendship with %s", round, crossedBy, crossed.Body, other)
		}
		if f := alice.Friends(); len(f) != 1 || f[0].User.ID != bobID {
			t.Fatalf("round %d: alice's friends = %+v, want only bob", round, f)
		}
		if f := bob.Friends(); len(f) != 1 || f[0].User.ID != aliceID {
			t.Fatalf("round %d: bob's friends = %+v, want only alice", round, f)
		}
		expectNoOpenRequests(t, alice, bob)
	}
}

// expectCrossFormed checks that got, the answer crosser had requesting
// sender back, is their Amistad formed now, and that no Solicitud is left
// open in the pair.
func expectCrossFormed(t *testing.T, d *driver.Driver, got driver.Friendship, sender, crosser *driver.User) {
	t.Helper()
	me := sender.Me()
	if want := (driver.PublicProfile{ID: me.ID, Username: me.Username}); got.User != want {
		t.Fatalf("friendship user = %+v, want the first sender %+v", got.User, want)
	}
	if !got.Since.Equal(d.H.Clock.Now().Truncate(time.Microsecond)) {
		t.Fatalf("since = %v, want the moment of the cross request %v", got.Since, d.H.Clock.Now())
	}
	if f := sender.Friends(); len(f) != 1 || f[0].User.ID != crosser.Me().ID {
		t.Fatalf("%s's friends = %+v, want only the crosser", sender.Email, f)
	}
	expectNoOpenRequests(t, sender, crosser)
}

func expectNoOpenRequests(t *testing.T, users ...*driver.User) {
	t.Helper()
	for _, u := range users {
		if got := u.Outgoing(); len(got) != 0 {
			t.Fatalf("%s's outgoing = %+v, want none", u.Email, got)
		}
		if got := u.Incoming(); len(got) != 0 {
			t.Fatalf("%s's incoming = %+v, want none", u.Email, got)
		}
	}
}
