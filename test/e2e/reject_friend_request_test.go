package e2e_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/luiscazzullo/chat-server/test/e2e"
	"github.com/luiscazzullo/chat-server/test/e2e/driver"
)

func TestARejectedRequestLeavesTheRecipientsIncoming(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	carol := d.RegisterVerified("carol")
	fromAlice := alice.SendFriendRequest(bob)
	d.H.Clock.Advance(time.Minute)
	fromCarol := carol.SendFriendRequest(bob)

	bob.Reject(fromAlice)

	got := bob.Incoming()
	if len(got) != 1 || got[0].ID != fromCarol.ID {
		t.Fatalf("incoming = %+v, want only carol's request %s", got, fromCarol.ID)
	}
}

// The sender cannot tell a rejected Solicitud from a pending one: its
// outgoing reads the same, byte for byte (Rechazo silencioso).
func TestTheSenderCannotTellARequestWasRejected(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	carol := d.RegisterVerified("carol")
	alice.SendFriendRequest(carol)
	d.H.Clock.Advance(time.Minute)
	req := alice.SendFriendRequest(bob)
	before := d.API.Outgoing(alice.Session.AccessToken, "")
	before.ExpectStatus(http.StatusOK)

	d.H.Clock.Advance(time.Minute)
	bob.Reject(req)

	d.API.Outgoing(alice.Session.AccessToken, "").ExpectSameAs(before)
}

// Rejecting closes the Solicitud for its recipient: neither rejecting nor
// accepting it again finds it (spec story 12).
func TestARejectedRequestIsNotFoundToItsRecipient(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	req := alice.SendFriendRequest(bob)
	bob.Reject(req)

	for name, act := range map[string]func(token, id string) *e2e.Response{
		"reject again": d.API.RejectFriendRequest,
		"accept":       d.API.AcceptFriendRequest,
	} {
		t.Run(name, func(t *testing.T) {
			res := act(bob.Session.AccessToken, req.ID)

			res.ExpectStatus(http.StatusNotFound)
			res.ExpectErrorCode("not_found")
		})
	}
	if got := bob.Friends(); len(got) != 0 {
		t.Fatalf("bob's friends = %+v, want none", got)
	}
}

// Only the recipient may reject; to anyone else the Solicitud does not
// exist, so nothing is revealed about it (spec story 13).
func TestOnlyTheRecipientCanRejectARequest(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	carol := d.RegisterVerified("carol")
	req := alice.SendFriendRequest(bob)
	unknown := d.API.RejectFriendRequest(carol.Session.AccessToken, "01900000-0000-7000-8000-000000000000")
	unknown.ExpectStatus(http.StatusNotFound)
	unknown.ExpectErrorCode("not_found")

	for name, u := range map[string]*driver.User{"the sender": alice, "a third party": carol} {
		t.Run(name, func(t *testing.T) {
			res := d.API.RejectFriendRequest(u.Session.AccessToken, req.ID)

			res.ExpectSameAs(unknown)
		})
	}
	// Neither attempt rejected it: it is still pending for its recipient.
	if got := bob.Incoming(); len(got) != 1 || got[0].ID != req.ID {
		t.Fatalf("bob's incoming = %+v, want %s", got, req.ID)
	}
}

func TestRejectingAMalformedRequestIDIsNotFound(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	bob := d.RegisterVerified("bob")

	res := d.API.RejectFriendRequest(bob.Session.AccessToken, "not-a-uuid")

	res.ExpectStatus(http.StatusNotFound)
	res.ExpectErrorCode("not_found")
}

func TestRejectRequiresAValidBearer(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	req := alice.SendFriendRequest(bob)

	res := d.H.PostWithAuthorization("/friend-requests/"+req.ID+"/reject", "")

	res.ExpectStatus(http.StatusUnauthorized)
	res.ExpectErrorCode("unauthorized")
}
