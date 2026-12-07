//go:build smoke

// Package smoke is the black-box smoke test of ADR-0011: it builds the real
// binary, starts it with its environment configuration against Postgres and
// walks the main journey over HTTP, covering what the in-process e2e suite
// does not: configuration, startup, migrations, the real clock and shutdown.
//
// It is behind the smoke build tag, apart from the in-process suite: run it
// with `make test-smoke`. Postgres comes from E2E_DATABASE_URL when set,
// otherwise from testcontainers (see test/internal/pgtest).
package smoke

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/luiscazzullo/chat-server/test/internal/pgtest"
)

const (
	startupTimeout  = 60 * time.Second
	shutdownTimeout = 15 * time.Second
)

func TestRegisterVerifyLoginMe(t *testing.T) {
	srv := start(t)

	const (
		email    = "smoke@example.com"
		username = "smoke"
		password = "correct horse battery"
	)
	srv.post("/auth/register", map[string]string{"email": email, "username": username, "password": password}, http.StatusAccepted, nil)

	token := srv.mailToken(email, "verify_email")
	srv.post("/auth/verify-email", map[string]string{"token": token}, http.StatusNoContent, nil)

	var tokens struct {
		AccessToken string `json:"access_token"`
	}
	srv.post("/auth/login", map[string]string{"email": email, "password": password}, http.StatusOK, &tokens)
	if tokens.AccessToken == "" {
		t.Fatal("login returned no access_token")
	}

	var me struct {
		ID       string `json:"id"`
		Username string `json:"username"`
		Email    string `json:"email"`
	}
	srv.do(http.MethodGet, "/me", tokens.AccessToken, nil, http.StatusOK, &me)
	if me.ID == "" || me.Username != username || me.Email != email {
		t.Fatalf("/me = %+v, want username %q and email %q", me, username, email)
	}
}

// server is the running binary.
type server struct {
	t       *testing.T
	baseURL string
	mailDir string
	output  *syncBuffer
}

// start builds the binary, gives it a fresh database and starts it, waiting
// until /healthz answers 200. On cleanup it stops the binary with SIGTERM and
// fails the test unless it exits cleanly.
func start(t *testing.T) *server {
	t.Helper()
	ctx := context.Background()

	bin := build(t)

	adminURL, stopPG, err := pgtest.Server(ctx)
	if err != nil {
		t.Fatalf("postgres: %v", err)
	}
	t.Cleanup(stopPG)
	dbName := "chat_smoke_" + pgtest.RandomSuffix()
	if err := pgtest.CreateDatabase(ctx, adminURL, dbName, ""); err != nil {
		t.Fatalf("create database: %v", err)
	}
	t.Cleanup(func() {
		if err := pgtest.DropDatabase(context.Background(), adminURL, dbName); err != nil {
			t.Errorf("drop database: %v", err)
		}
	})

	addr := freeAddr(t)
	mailDir := filepath.Join(t.TempDir(), "mail")
	srv := &server{t: t, baseURL: "http://" + addr, mailDir: mailDir, output: &syncBuffer{}}

	cmd := exec.Command(bin)
	// Only the variables the server reads, so nothing from the caller's
	// environment or .env leaks into the configuration under test.
	cmd.Env = []string{
		"HTTP_ADDR=" + addr,
		"DATABASE_URL=" + pgtest.WithDatabase(adminURL, dbName),
		"JWT_SECRET=smoke-only-secret-that-is-at-least-32-bytes",
		"MAIL_DIR=" + mailDir,
	}
	cmd.Stdout, cmd.Stderr = srv.output, srv.output
	// Cleanup does not run if the test binary itself dies (a -timeout
	// panic, an interrupt), so where the OS allows, tie the server's life
	// to it as well.
	cmd.SysProcAttr = dieWithParent()
	if err := cmd.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()

	// Registered after the database cleanup, so it runs first: the binary
	// stops before its database is dropped.
	t.Cleanup(func() {
		if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
			t.Errorf("signal server: %v", err)
		}
		select {
		case err := <-exited:
			if err != nil {
				t.Errorf("server did not exit cleanly after SIGTERM: %v\n%s", err, srv.output)
			}
		case <-time.After(shutdownTimeout):
			_ = cmd.Process.Kill()
			<-exited
			t.Errorf("server did not stop within %s of SIGTERM; killed\n%s", shutdownTimeout, srv.output)
		}
	})

	srv.waitHealthy(exited)
	return srv
}

// build compiles cmd/server into a temporary directory and returns its path.
func build(t *testing.T) string {
	t.Helper()
	root, err := moduleRoot()
	if err != nil {
		t.Fatalf("find module root: %v", err)
	}
	bin := filepath.Join(t.TempDir(), "server")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/server")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return bin
}

func moduleRoot() (string, error) {
	out, err := exec.Command("go", "env", "GOMOD").Output()
	if err != nil {
		return "", err
	}
	gomod := strings.TrimSpace(string(out))
	if gomod == "" || gomod == os.DevNull {
		return "", errors.New("not inside a Go module")
	}
	return filepath.Dir(gomod), nil
}

// freeAddr returns a loopback address with a port nothing listens on now.
func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("find free port: %v", err)
	}
	defer l.Close()
	return l.Addr().String()
}

// waitHealthy polls /healthz until it answers 200, failing the test if the
// binary exits first or startupTimeout passes.
func (s *server) waitHealthy(exited <-chan error) {
	s.t.Helper()
	deadline := time.Now().Add(startupTimeout)
	for {
		res, err := http.Get(s.baseURL + "/healthz")
		if err == nil {
			res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return
			}
		}
		select {
		case err := <-exited:
			s.t.Fatalf("server exited during startup: %v\n%s", err, s.output)
		case <-time.After(100 * time.Millisecond):
		}
		if time.Now().After(deadline) {
			s.t.Fatalf("/healthz did not answer 200 within %s (last error: %v)\n%s", startupTimeout, err, s.output)
		}
	}
}

func (s *server) post(path string, body any, wantStatus int, out any) {
	s.t.Helper()
	s.do(http.MethodPost, path, "", body, wantStatus, out)
}

// do sends a request with an optional JSON body and Bearer token, fails the
// test unless it answers wantStatus, and decodes the response into out if
// not nil.
func (s *server) do(method, path, bearer string, body any, wantStatus int, out any) {
	s.t.Helper()
	var reqBody io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			s.t.Fatalf("encode body: %v", err)
		}
		reqBody = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, s.baseURL+path, reqBody)
	if err != nil {
		s.t.Fatalf("build request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		s.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode != wantStatus {
		s.t.Fatalf("%s %s = %d %s, want %d\n%s", method, path, res.StatusCode, raw, wantStatus, s.output)
	}
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			s.t.Fatalf("%s %s: decode %s: %v", method, path, raw, err)
		}
	}
}

// mailToken returns the token of the latest mail of kind sent to recipient,
// read from the binary's MAIL_DIR.
func (s *server) mailToken(recipient, kind string) string {
	s.t.Helper()
	entries, err := os.ReadDir(s.mailDir)
	if err != nil {
		s.t.Fatalf("read mail directory: %v\n%s", err, s.output)
	}
	token := ""
	for _, e := range entries { // sorted by name: oldest mail first
		if filepath.Ext(e.Name()) != ".json" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(s.mailDir, e.Name()))
		if err != nil {
			s.t.Fatalf("read mail: %v", err)
		}
		// The FileMailer format, the binary's contract with this test.
		var m struct {
			To    string `json:"to"`
			Kind  string `json:"kind"`
			Token string `json:"token"`
		}
		if err := json.Unmarshal(raw, &m); err != nil {
			s.t.Fatalf("decode mail %s: %v", raw, err)
		}
		if m.To == recipient && m.Kind == kind {
			token = m.Token
		}
	}
	if token == "" {
		s.t.Fatalf("no %s mail with a token for %s in %s\n%s", kind, recipient, s.mailDir, s.output)
	}
	return token
}

// syncBuffer collects the binary's output, written from its pipes'
// goroutines and read by the test on failure.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return fmt.Sprintf("--- server output ---\n%s", b.buf.String())
}
