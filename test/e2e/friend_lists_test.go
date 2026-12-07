package e2e_test

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/luiscazzullo/chat-server/test/e2e"
	"github.com/luiscazzullo/chat-server/test/e2e/driver"
)

func TestFriendsListsBothUsuariosOfAnAmistad(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	formed := d.MakeFriends(alice, bob)

	wantSince := formed.Since
	if got := alice.Friends(); len(got) != 1 || got[0].User != (driver.PublicProfile{ID: bob.Me().ID, Username: "bob"}) || !got[0].Since.Equal(wantSince) {
		t.Fatalf("alice's friends = %+v, want only bob since %v", got, wantSince)
	}
	if got := bob.Friends(); len(got) != 1 || got[0].User != (driver.PublicProfile{ID: alice.Me().ID, Username: "alice"}) || !got[0].Since.Equal(wantSince) {
		t.Fatalf("bob's friends = %+v, want only alice since %v", got, wantSince)
	}
}

func TestListsAreEmptyForANewUsuario(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	if got := alice.Friends(); len(got) != 0 {
		t.Fatalf("friends = %+v, want none", got)
	}
	if got := alice.Incoming(); len(got) != 0 {
		t.Fatalf("incoming = %+v, want none", got)
	}
	if got := alice.Outgoing(); len(got) != 0 {
		t.Fatalf("outgoing = %+v, want none", got)
	}
}

func TestIncomingListsTheRequestsSentToMe(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	carol := d.RegisterVerified("carol")
	fromAlice := alice.SendFriendRequest(bob)
	d.H.Clock.Advance(time.Minute)
	fromCarol := carol.SendFriendRequest(bob)

	got := bob.Incoming()

	want := []driver.ReceivedRequest{
		{ID: fromCarol.ID, From: driver.PublicProfile{ID: carol.Me().ID, Username: "carol"}, CreatedAt: fromCarol.CreatedAt},
		{ID: fromAlice.ID, From: driver.PublicProfile{ID: alice.Me().ID, Username: "alice"}, CreatedAt: fromAlice.CreatedAt},
	}
	if len(got) != len(want) {
		t.Fatalf("incoming = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i].ID != want[i].ID || got[i].From != want[i].From || !got[i].CreatedAt.Equal(want[i].CreatedAt) {
			t.Fatalf("incoming[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
	// A Solicitud is incoming only for its recipient.
	if got := alice.Incoming(); len(got) != 0 {
		t.Fatalf("the sender's incoming = %+v, want none", got)
	}
}

func TestOutgoingListsTheRequestsISentAsPending(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	carol := d.RegisterVerified("carol")
	toBob := alice.SendFriendRequest(bob)
	d.H.Clock.Advance(time.Minute)
	toCarol := alice.SendFriendRequest(carol)

	got := alice.Outgoing()

	want := []driver.FriendRequest{toCarol, toBob} // as sending them answered
	if len(got) != len(want) {
		t.Fatalf("outgoing = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i].ID != want[i].ID || got[i].To != want[i].To || got[i].Status != "pending" || !got[i].CreatedAt.Equal(want[i].CreatedAt) {
			t.Fatalf("outgoing[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
	// A Solicitud is outgoing only for its sender.
	if got := bob.Outgoing(); len(got) != 0 {
		t.Fatalf("the recipient's outgoing = %+v, want none", got)
	}
}

func TestAnAcceptedRequestLeavesTheRequestListsForFriends(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	bob.Accept(alice.SendFriendRequest(bob))

	if got := bob.Incoming(); len(got) != 0 {
		t.Fatalf("the recipient's incoming = %+v, want none", got)
	}
	if got := alice.Outgoing(); len(got) != 0 {
		t.Fatalf("the sender's outgoing = %+v, want none", got)
	}
	if got := alice.Friends(); len(got) != 1 || got[0].User.Username != "bob" {
		t.Fatalf("alice's friends = %+v, want bob", got)
	}
	if got := bob.Friends(); len(got) != 1 || got[0].User.Username != "alice" {
		t.Fatalf("bob's friends = %+v, want alice", got)
	}
}

// listed is an item of any of the three lists, as the pagination tests
// compare them: who the other Usuario is and when it was created.
type listed struct {
	username  string
	createdAt time.Time
}

// asListed adapts the pages of one list to what expectPaginated compares.
func asListed[T any](pages func(cursor string) driver.Page[T], toListed func(T) listed) func(string) driver.Page[listed] {
	return func(cursor string) driver.Page[listed] {
		p := pages(cursor)
		out := driver.Page[listed]{NextCursor: p.NextCursor}
		for _, it := range p.Items {
			out.Items = append(out.Items, toListed(it))
		}
		return out
	}
}

// pageSize is what the pagination tests build the server with: three items
// span two pages.
const pageSize = 2

// expectPaginated walks a list of three items, created in the order
// first, second, third, where first and second share an instant and third
// is newer. Newest first, the page boundary falls between the tied two, so
// the walk must break the tie the same way on both sides of the cursor.
func expectPaginated(t *testing.T, pages func(cursor string) driver.Page[listed], first, second, third string) {
	t.Helper()
	var all []listed
	cursor := ""
	for n := 1; ; n++ {
		p := pages(cursor)
		if n == 1 && (len(p.Items) != pageSize || p.NextCursor == "") {
			t.Fatalf("first page = %+v, want %d items and a next cursor", p, pageSize)
		}
		all = append(all, p.Items...)
		if p.NextCursor == "" {
			if n != 2 {
				t.Fatalf("list ended after %d pages, want 2", n)
			}
			break
		}
		if n == 2 {
			t.Fatalf("second page has a next cursor, want it to be the last")
		}
		cursor = p.NextCursor
	}
	if len(all) != 3 || all[0].username != third {
		t.Fatalf("items = %+v, want %s first, then %s and %s", all, third, first, second)
	}
	seen := map[string]bool{}
	for i, it := range all {
		if seen[it.username] {
			t.Fatalf("items = %+v, %s repeated", all, it.username)
		}
		seen[it.username] = true
		if i > 0 && it.createdAt.After(all[i-1].createdAt) {
			t.Fatalf("items = %+v, want newest first", all)
		}
	}
	if !seen[first] || !seen[second] {
		t.Fatalf("items = %+v, want %s and %s", all, first, second)
	}
}

func TestFriendsArePaginatedNewestFirst(t *testing.T) {
	t.Parallel()
	d := driver.New(t, e2e.WithFriendshipPageSize(pageSize))
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	carol := d.RegisterVerified("carol")
	dave := d.RegisterVerified("dave")
	d.MakeFriends(bob, alice)
	d.MakeFriends(carol, alice)
	d.H.Clock.Advance(time.Minute)
	d.MakeFriends(dave, alice)

	expectPaginated(t, asListed(alice.FriendsPage, func(f driver.Friendship) listed { return listed{f.User.Username, f.Since} }),
		"bob", "carol", "dave")
}

func TestIncomingIsPaginatedNewestFirst(t *testing.T) {
	t.Parallel()
	d := driver.New(t, e2e.WithFriendshipPageSize(pageSize))
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	carol := d.RegisterVerified("carol")
	dave := d.RegisterVerified("dave")
	bob.SendFriendRequest(alice)
	carol.SendFriendRequest(alice)
	d.H.Clock.Advance(time.Minute)
	dave.SendFriendRequest(alice)

	expectPaginated(t, asListed(alice.IncomingPage, func(r driver.ReceivedRequest) listed { return listed{r.From.Username, r.CreatedAt} }),
		"bob", "carol", "dave")
}

func TestOutgoingIsPaginatedNewestFirst(t *testing.T) {
	t.Parallel()
	d := driver.New(t, e2e.WithFriendshipPageSize(pageSize))
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	carol := d.RegisterVerified("carol")
	dave := d.RegisterVerified("dave")
	alice.SendFriendRequest(bob)
	alice.SendFriendRequest(carol)
	d.H.Clock.Advance(time.Minute)
	alice.SendFriendRequest(dave)

	expectPaginated(t, asListed(alice.OutgoingPage, func(r driver.FriendRequest) listed { return listed{r.To.Username, r.CreatedAt} }),
		"bob", "carol", "dave")
}

// A page holding the last items is the last, even when they fill it.
func TestAFullLastPageHasNoNextCursor(t *testing.T) {
	t.Parallel()
	d := driver.New(t, e2e.WithFriendshipPageSize(pageSize))
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	carol := d.RegisterVerified("carol")
	alice.SendFriendRequest(bob)
	alice.SendFriendRequest(carol)

	p := alice.OutgoingPage("")

	if len(p.Items) != pageSize || p.NextCursor != "" {
		t.Fatalf("page = %+v, want both requests and no next cursor", p)
	}
}

// lists are the three list endpoints, for the contract tests every one of
// them shares.
var lists = map[string]func(api driver.API, accessToken, cursor string) *e2e.Response{
	"friends":  driver.API.Friends,
	"incoming": driver.API.Incoming,
	"outgoing": driver.API.Outgoing,
}

func TestListsRejectAnInvalidCursor(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")

	for name, list := range lists {
		for kind, cursor := range map[string]string{
			"garbage":        "not a cursor!",
			"truncated":      "AAAAAAAA",
			"another base64": "aGVsbG8gd29ybGQ",
			// Well formed, but at a time before any Postgres timestamp.
			"out of range": base64.RawURLEncoding.EncodeToString(append([]byte{0x80, 0, 0, 0, 0, 0, 0, 0}, make([]byte, 16)...)),
		} {
			t.Run(name+"/"+kind, func(t *testing.T) {
				res := list(d.API, alice.Session.AccessToken, cursor)

				res.ExpectStatus(http.StatusBadRequest)
				res.ExpectErrorCode("validation_error")
				res.ExpectErrorDetail("cursor")
			})
		}
	}
}

func TestListsRequireAValidBearer(t *testing.T) {
	t.Parallel()
	d := driver.New(t)

	for name, path := range map[string]string{
		"friends":  "/friends",
		"incoming": "/friend-requests/incoming",
		"outgoing": "/friend-requests/outgoing",
	} {
		t.Run(name, func(t *testing.T) {
			res := d.H.GetWithAuthorization(path, "")

			res.ExpectStatus(http.StatusUnauthorized)
			res.ExpectErrorCode("unauthorized")
		})
	}
}

// The wire shape of each list, with next_cursor present and null on the last
// page.
func TestListsAnswerTheirContractShape(t *testing.T) {
	t.Parallel()
	d := driver.New(t)
	alice := d.RegisterVerified("alice")
	bob := d.RegisterVerified("bob")
	carol := d.RegisterVerified("carol")
	d.MakeFriends(alice, bob)
	alice.SendFriendRequest(carol)
	aliceID, bobID, carolID := alice.Me().ID, bob.Me().ID, carol.Me().ID

	for name, tc := range map[string]struct {
		as       *driver.User
		list     string
		wantKeys []string
		other    string // the key holding the other Usuario
		otherID  string
	}{
		"friends":  {alice, "friends", []string{"user", "since"}, "user", bobID},
		"incoming": {carol, "incoming", []string{"id", "from", "created_at"}, "from", aliceID},
		"outgoing": {alice, "outgoing", []string{"id", "to", "status", "created_at"}, "to", carolID},
	} {
		t.Run(name, func(t *testing.T) {
			res := lists[tc.list](d.API, tc.as.Session.AccessToken, "")

			res.ExpectStatus(http.StatusOK)
			var body map[string]json.RawMessage
			if err := json.Unmarshal(res.Body, &body); err != nil {
				t.Fatalf("body is not a JSON object: %s", res.Body)
			}
			if string(body["next_cursor"]) != "null" || len(body) != 2 {
				t.Fatalf("body = %s, want items and a null next_cursor", res.Body)
			}
			var items []map[string]json.RawMessage
			if err := json.Unmarshal(body["items"], &items); err != nil || len(items) != 1 {
				t.Fatalf("items = %s, want one", body["items"])
			}
			item := items[0]
			if len(item) != len(tc.wantKeys) {
				t.Fatalf("item = %s, want exactly the keys %v", res.Body, tc.wantKeys)
			}
			for _, k := range tc.wantKeys {
				if _, ok := item[k]; !ok {
					t.Fatalf("item = %s, has no %q", res.Body, k)
				}
			}
			var other map[string]string
			if err := json.Unmarshal(item[tc.other], &other); err != nil || len(other) != 2 || other["id"] != tc.otherID || other["username"] == "" {
				t.Fatalf("%s = %s, want {id: %s, username}", tc.other, item[tc.other], tc.otherID)
			}
			if status, ok := item["status"]; ok && string(status) != `"pending"` {
				t.Fatalf("status = %s, want \"pending\"", status)
			}
		})
	}
}
