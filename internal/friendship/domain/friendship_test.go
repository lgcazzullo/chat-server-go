package domain_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/luiscazzullo/chat-server/internal/friendship/domain"
	"github.com/luiscazzullo/chat-server/internal/shared"
)

func TestPairOfIsTheSameInEitherOrder(t *testing.T) {
	low := shared.UserID(uuid.MustParse("01900000-0000-7000-8000-000000000001"))
	high := shared.UserID(uuid.MustParse("ff000000-0000-7000-8000-000000000000"))
	want := domain.Pair{A: low, B: high}

	if got := domain.PairOf(low, high); got != want {
		t.Fatalf("PairOf(low, high) = %v, want %v", got, want)
	}
	if got := domain.PairOf(high, low); got != want {
		t.Fatalf("PairOf(high, low) = %v, want %v", got, want)
	}
}
