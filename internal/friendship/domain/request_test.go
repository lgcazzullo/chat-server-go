package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/luiscazzullo/chat-server/internal/friendship/domain"
	"github.com/luiscazzullo/chat-server/internal/shared"
)

var (
	sender    = shared.UserID(uuid.MustParse("01900000-0000-7000-8000-000000000001"))
	recipient = shared.UserID(uuid.MustParse("01900000-0000-7000-8000-000000000002"))
	stranger  = shared.UserID(uuid.MustParse("01900000-0000-7000-8000-000000000003"))
)

func pendingRequest(t *testing.T) domain.FriendRequest {
	t.Helper()
	id := domain.RequestID(uuid.MustParse("01900000-0000-7000-8000-0000000000aa"))
	r, err := domain.NewFriendRequest(id, sender, recipient, time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestTheRecipientRejectsAPendingRequest(t *testing.T) {
	got, err := pendingRequest(t).Reject(recipient)

	if err != nil {
		t.Fatalf("Reject by the recipient: %v", err)
	}
	if got.Status != domain.RequestRejected {
		t.Fatalf("status = %q, want %q", got.Status, domain.RequestRejected)
	}
}

func TestOnlyThePendingRequestsRecipientCanRejectIt(t *testing.T) {
	rejected, err := pendingRequest(t).Reject(recipient)
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		req domain.FriendRequest
		by  shared.UserID
	}{
		"the sender":       {pendingRequest(t), sender},
		"a third party":    {pendingRequest(t), stranger},
		"already rejected": {rejected, recipient},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := c.req.Reject(c.by); !errors.Is(err, domain.ErrRequestNotFound) {
				t.Fatalf("err = %v, want ErrRequestNotFound", err)
			}
		})
	}
}

func TestTheSenderCancelsARequestPendingOrRejected(t *testing.T) {
	rejected, err := pendingRequest(t).Reject(recipient)
	if err != nil {
		t.Fatal(err)
	}
	for name, req := range map[string]domain.FriendRequest{
		"pending":  pendingRequest(t),
		"rejected": rejected,
	} {
		t.Run(name, func(t *testing.T) {
			if err := req.Cancel(sender); err != nil {
				t.Fatalf("Cancel by the sender: %v", err)
			}
		})
	}
}

func TestOnlyTheSenderCanCancelARequest(t *testing.T) {
	for name, by := range map[string]shared.UserID{
		"the recipient": recipient,
		"a third party": stranger,
	} {
		t.Run(name, func(t *testing.T) {
			if err := pendingRequest(t).Cancel(by); !errors.Is(err, domain.ErrRequestNotFound) {
				t.Fatalf("err = %v, want ErrRequestNotFound", err)
			}
		})
	}
}

func TestTheRecipientRequestingBackFormsTheFriendship(t *testing.T) {
	rejected, err := pendingRequest(t).Reject(recipient)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 8, 10, 0, 0, 123456789, time.UTC)
	for name, req := range map[string]domain.FriendRequest{
		"pending":  pendingRequest(t),
		"rejected": rejected,
	} {
		t.Run(name, func(t *testing.T) {
			f, crossed := req.RequestedAgainBy(recipient, now)

			if !crossed {
				t.Fatal("crossed = false, want a Solicitud cruzada")
			}
			want := domain.Friendship{
				Pair:      domain.PairOf(sender, recipient),
				CreatedAt: time.Date(2026, 12, 8, 10, 0, 0, 123456000, time.UTC),
			}
			if f != want {
				t.Fatalf("friendship = %+v, want %+v", f, want)
			}
		})
	}
}

func TestTheSenderRequestingAgainIsAResend(t *testing.T) {
	if _, crossed := pendingRequest(t).RequestedAgainBy(sender, time.Now()); crossed {
		t.Fatal("crossed = true, want a resend")
	}
}
