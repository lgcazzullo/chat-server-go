package e2e_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/luiscazzullo/chat-server/test/e2e/driver"
)

// Unfriend ends the Amistad for both of its Usuarios (spec story 20).
func TestUnfriendEndsTheFriendshipForBoth(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	d.MakeFriends(alice, bob)

	bob.Unfriend(alice)

	if got := alice.Friends(); len(got) != 0 {
		t.Fatalf("alice's friends = %+v, want none", got)
	}
	if got := bob.Friends(); len(got) != 0 {
		t.Fatalf("bob's friends = %+v, want none", got)
	}
}

// Unfriend is silent: nothing is published that could tell the other
// Usuario (ADR-0006; spec, Eventos).
func TestUnfriendPublishesNoEvent(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	d.MakeFriends(alice, bob)
	before := d.PublishedEvents()

	alice.Unfriend(bob)

	if after := d.PublishedEvents(); after != before {
		t.Fatalf("%d events published by Unfriend, want none", after-before)
	}
}

// After an Unfriend either Usuario may request again, and if the Amistad is
// formed again its "friends since" is the new date (spec story 21).
func TestAfterUnfriendEitherMayRequestAgain(t *testing.T) {
	for name, c := range map[string]struct{ from, to string }{
		"who unfriended":     {from: "alice", to: "bob"},
		"who was unfriended": {from: "bob", to: "alice"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d := driver.New(t)
			users := map[string]*driver.User{"alice": d.RegisterVerified("alice"), "bob": d.RegisterVerified("bob")}
			alice, bob := users["alice"], users["bob"]
			first := d.MakeFriends(alice, bob)
			alice.Unfriend(bob)
			d.H.Clock.Advance(time.Minute)
			from, to := users[c.from], users[c.to]

			formed := to.Accept(from.SendFriendRequest(to)) // the request is a 201

			if !formed.Since.After(first.Since) {
				t.Fatalf("since = %v, want after the first Amistad's %v", formed.Since, first.Since)
			}
			for _, u := range []*driver.User{alice, bob} {
				if got := u.Friends(); len(got) != 1 || !got[0].Since.Equal(formed.Since) {
					t.Fatalf("%s's friends = %+v, want one since %v", u.Me().Username, got, formed.Since)
				}
			}
		})
	}
}

// Unfriend with anyone who is not a friend answers the same 404, so it
// reveals nothing about who exists (spec story 22).
func TestUnfriendWithSomeoneWhoIsNotAFriendIsNotFound(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	carol := d.RegisterVerified("carol")
	pending := d.RegisterVerified("dave")
	alice.SendFriendRequest(pending)
	unknown := d.API.Unfriend(alice.Session.AccessToken, "01900000-0000-7000-8000-000000000000")
	unknown.ExpectStatus(http.StatusNotFound)
	unknown.ExpectErrorCode("not_found")
	d.MakeFriends(bob, carol)

	for name, id := range map[string]string{
		"a stranger":                     bob.Me().ID,
		"someone with a pending request": pending.Me().ID,
		"oneself":                        alice.Me().ID,
		"a malformed id":                 "not-a-uuid",
	} {
		t.Run(name, func(t *testing.T) {
			res := d.API.Unfriend(alice.Session.AccessToken, id)

			res.ExpectSameAs(unknown)
		})
	}
	// Someone else's Amistad is not touched either.
	d.API.Unfriend(alice.Session.AccessToken, carol.Me().ID).ExpectSameAs(unknown)
	if got := bob.Friends(); len(got) != 1 {
		t.Fatalf("bob's friends = %+v, want carol still", got)
	}
}

// Unfriend ends the Amistad, so it is no longer there to end.
func TestUnfriendingTwiceIsNotFound(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	d.MakeFriends(alice, bob)
	alice.Unfriend(bob)

	for name, c := range map[string]struct{ actor, friend *driver.User }{
		"who unfriended": {actor: alice, friend: bob},
		"the other":      {actor: bob, friend: alice},
	} {
		t.Run(name, func(t *testing.T) {
			res := d.API.Unfriend(c.actor.Session.AccessToken, c.friend.Me().ID)

			res.ExpectStatus(http.StatusNotFound)
			res.ExpectErrorCode("not_found")
		})
	}
}

func TestUnfriendRequiresAValidBearer(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	d.MakeFriends(alice, bob)

	res := d.H.DeleteWithAuthorization("/friends/"+bob.Me().ID, "")

	res.ExpectStatus(http.StatusUnauthorized)
	res.ExpectErrorCode("unauthorized")
	if got := alice.Friends(); len(got) != 1 {
		t.Fatalf("alice's friends = %+v, want bob still", got)
	}
}
