package mail_test

import (
	"context"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/luiscazzullo/chat-server/internal/identity/adapters/mail"
	"github.com/luiscazzullo/chat-server/internal/identity/app"
)

func TestFileMailerWritesEachMailAsJSONFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "outbox") // does not exist yet
	m, err := mail.NewFileMailer(dir)
	if err != nil {
		t.Fatalf("NewFileMailer: %v", err)
	}

	sent := []app.Mail{
		{To: "ana@example.com", Kind: app.MailVerifyEmail, Token: "tok-1"},
		{To: "bob@example.com", Kind: app.MailRegistrationAttempt},
		{To: "ana@example.com", Kind: app.MailResetPassword, Token: "tok-2"},
	}
	for _, s := range sent {
		if err := m.Send(context.Background(), s); err != nil {
			t.Fatalf("Send: %v", err)
		}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	var got []map[string]string
	for _, e := range entries { // ReadDir sorts by name: oldest mail first
		if filepath.Ext(e.Name()) != ".json" {
			t.Fatalf("unexpected file %q: only finished .json mails should be left", e.Name())
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatalf("read mail: %v", err)
		}
		var mail map[string]string
		if err := json.Unmarshal(raw, &mail); err != nil {
			t.Fatalf("decode %s: %v", raw, err)
		}
		got = append(got, mail)
	}
	want := []map[string]string{
		{"to": "ana@example.com", "kind": "verify_email", "token": "tok-1"},
		{"to": "bob@example.com", "kind": "registration_attempt", "token": ""},
		{"to": "ana@example.com", "kind": "reset_password", "token": "tok-2"},
	}
	if !slices.EqualFunc(got, want, maps.Equal) {
		t.Fatalf("mails = %v, want %v", got, want)
	}
}
