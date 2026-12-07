package mail

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/luiscazzullo/chat-server/internal/identity/app"
)

// FileMailer writes each mail as a JSON file, {"to", "kind", "token"}, into a
// directory instead of delivering it: a mailbox that a black-box test (or a
// developer) can read without parsing logs. Files are named so that sorting
// them by name lists the mails in the order they were sent, and each appears
// whole, under its final .json name, only once completely written.
type FileMailer struct {
	dir string
	seq *atomic.Uint64
}

// NewFileMailer returns a FileMailer writing into dir, creating it if needed.
func NewFileMailer(dir string) (FileMailer, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return FileMailer{}, fmt.Errorf("mail: create mail directory: %w", err)
	}
	return FileMailer{dir: dir, seq: new(atomic.Uint64)}, nil
}

type fileMail struct {
	To    string `json:"to"`
	Kind  string `json:"kind"`
	Token string `json:"token"`
}

func (m FileMailer) Send(_ context.Context, mail app.Mail) error {
	body, err := json.Marshal(fileMail{To: mail.To, Kind: string(mail.Kind), Token: mail.Token})
	if err != nil {
		return fmt.Errorf("mail: %w", err)
	}
	// The timestamp orders mails across restarts; the sequence breaks ties
	// within one process.
	name := fmt.Sprintf("%020d-%010d.json", time.Now().UnixNano(), m.seq.Add(1))

	// Write under a temporary name and rename, so a reader never sees a
	// partly written mail.
	tmp, err := os.CreateTemp(m.dir, ".mail-*.tmp")
	if err != nil {
		return fmt.Errorf("mail: %w", err)
	}
	defer os.Remove(tmp.Name()) // no-op once renamed
	if _, err := tmp.Write(body); err != nil {
		tmp.Close()
		return fmt.Errorf("mail: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("mail: %w", err)
	}
	if err := os.Rename(tmp.Name(), filepath.Join(m.dir, name)); err != nil {
		return fmt.Errorf("mail: %w", err)
	}
	return nil
}
