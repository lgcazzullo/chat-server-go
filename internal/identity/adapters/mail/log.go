// Package mail holds the v1 Mailers. A real email provider is out of scope, so
// none delivers: LogMailer, the default, writes each mail to the log, and
// FileMailer writes each to a file in a directory.
package mail

import (
	"context"
	"log/slog"

	"github.com/luiscazzullo/chat-server/internal/identity/app"
)

type LogMailer struct{ Logger *slog.Logger }

func (m LogMailer) Send(ctx context.Context, mail app.Mail) error {
	logger := m.Logger
	if logger == nil {
		logger = slog.Default()
	}
	// The token is logged on purpose: with no real provider, the log is the mailbox.
	logger.InfoContext(ctx, "mail", "to", mail.To, "kind", mail.Kind, "token", mail.Token)
	return nil
}
