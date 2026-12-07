package e2e_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/luiscazzullo/chat-server/test/e2e/driver"
)

func TestRecipientAcceptsAFriendRequest(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	req := alice.SendFriendRequest(bob)
	d.H.Clock.Advance(5 * time.Minute)

	got := bob.Accept(req)

	want := driver.PublicProfile{ID: alice.Me().ID, Username: "alice"}
	if got.User != want {
		t.Fatalf("friendship user = %+v, want the sender %+v", got.User, want)
	}
	if !got.Since.Equal(d.H.Clock.Now().Truncate(time.Microsecond)) {
		t.Fatalf("since = %v, want the moment of acceptance %v", got.Since, d.H.Clock.Now())
	}
}

func TestFriendsCannotRequestEachOtherAgain(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	d.MakeFriends(alice, bob)

	for name, pair := range map[string][2]*driver.User{
		"the sender":    {alice, bob},
		"the recipient": {bob, alice},
	} {
		t.Run(name, func(t *testing.T) {
			from, to := pair[0], pair[1]
			res := d.API.SendFriendRequest(from.Session.AccessToken, to.Me().ID)

			res.ExpectStatus(http.StatusConflict)
			res.ExpectErrorCode("already_friends")
		})
	}
}

// Accepting closes the Solicitud, so it is no longer there to accept.
func TestAcceptingTheSameRequestTwiceIsNotFound(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	req := alice.SendFriendRequest(bob)
	bob.Accept(req)

	res := d.API.AcceptFriendRequest(bob.Session.AccessToken, req.ID)

	res.ExpectStatus(http.StatusNotFound)
	res.ExpectErrorCode("not_found")
}

// Only the recipient may accept; to anyone else the Solicitud does not exist,
// so nothing is revealed about it (spec story 13).
func TestOnlyTheRecipientCanAcceptARequest(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	carol := d.RegisterVerified("carol")
	req := alice.SendFriendRequest(bob)
	unknown := d.API.AcceptFriendRequest(carol.Session.AccessToken, "01900000-0000-7000-8000-000000000000")
	unknown.ExpectStatus(http.StatusNotFound)

	for name, u := range map[string]*driver.User{"the sender": alice, "a third party": carol} {
		t.Run(name, func(t *testing.T) {
			res := d.API.AcceptFriendRequest(u.Session.AccessToken, req.ID)

			res.ExpectSameAs(unknown)
		})
	}
	// Neither attempt closed it: its recipient can still accept it.
	bob.Accept(req)
}

func TestAcceptingAnUnknownOrMalformedRequestIsNotFound(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	bob := d.RegisterVerified("bob")

	for name, id := range map[string]string{
		"unknown":   "01900000-0000-7000-8000-000000000000",
		"malformed": "not-a-uuid",
	} {
		t.Run(name, func(t *testing.T) {
			res := d.API.AcceptFriendRequest(bob.Session.AccessToken, id)

			res.ExpectStatus(http.StatusNotFound)
			res.ExpectErrorCode("not_found")
		})
	}
}

func TestAcceptRequiresAValidBearer(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	req := alice.SendFriendRequest(bob)

	res := d.H.PostWithAuthorization("/friend-requests/"+req.ID+"/accept", "")

	res.ExpectStatus(http.StatusUnauthorized)
	res.ExpectErrorCode("unauthorized")
}
