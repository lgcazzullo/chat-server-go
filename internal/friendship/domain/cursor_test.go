package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/luiscazzullo/chat-server/internal/friendship/domain"
)

func TestCursorReadsBackWhatItWrote(t *testing.T) {
	want := domain.Cursor{
		CreatedAt: time.Date(2026, 1, 1, 12, 0, 0, 123456000, time.UTC),
		ID:        uuid.MustParse("01900000-0000-7000-8000-000000000001"),
	}

	got, err := domain.ParseCursor(want.String())

	if err != nil || !got.CreatedAt.Equal(want.CreatedAt) || got.ID != want.ID {
		t.Fatalf("ParseCursor(%q) = %+v, %v; want %+v", want.String(), got, err, want)
	}
}

func TestParseCursorRejectsWhatItDidNotWrite(t *testing.T) {
	valid := domain.Cursor{CreatedAt: time.Unix(0, 0), ID: uuid.New()}.String()
	for name, raw := range map[string]string{
		"not base64":    "not a cursor!",
		"too short":     valid[:len(valid)-4],
		"too long":      valid + "AAAA",
		"padded base64": valid + "=",
		"before 1970":   domain.Cursor{CreatedAt: time.Unix(-1, 0), ID: uuid.New()}.String(),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := domain.ParseCursor(raw); !errors.Is(err, domain.ErrInvalidCursor) {
				t.Fatalf("ParseCursor(%q) error = %v, want ErrInvalidCursor", raw, err)
			}
		})
	}
}
