package e2e

import (
	"context"
	"sync"

	"github.com/luiscazzullo/chat-server/internal/identity/app"
)

// Kinds of mail the server sends, re-exported so tests need not import app.
const (
	MailVerifyEmail         = app.MailVerifyEmail
	MailRegistrationAttempt = app.MailRegistrationAttempt
)

// FakeMailer captures every mail by recipient instead of delivering it.
type FakeMailer struct {
	mu   sync.Mutex
	sent map[string][]app.Mail
}

func NewFakeMailer() *FakeMailer { return &FakeMailer{sent: map[string][]app.Mail{}} }

func (m *FakeMailer) Send(_ context.Context, mail app.Mail) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent[mail.To] = append(m.sent[mail.To], mail)
	return nil
}

// Of returns the mails of kind sent to recipient, oldest first.
func (m *FakeMailer) Of(recipient string, kind app.MailKind) []app.Mail {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []app.Mail
	for _, mail := range m.sent[recipient] {
		if mail.Kind == kind {
			out = append(out, mail)
		}
	}
	return out
}

// Tokens returns the tokens carried by the mails of kind sent to recipient, oldest first.
func (m *FakeMailer) Tokens(recipient string, kind app.MailKind) []string {
	var out []string
	for _, mail := range m.Of(recipient, kind) {
		out = append(out, mail.Token)
	}
	return out
}
