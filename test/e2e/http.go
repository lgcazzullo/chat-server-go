package e2e

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"
)

// client bounds every request so a hung handler fails the test instead of
// stalling the whole suite.
var client = &http.Client{Timeout: 10 * time.Second}

// Response is a captured HTTP response with assertion helpers.
type Response struct {
	t      *testing.T
	Status int
	Body   []byte
}

// Get issues a raw GET against the server. Feature tests should prefer the
// typed driver actions; raw access is for contract tests.
func (h *H) Get(path string) *Response {
	h.t.Helper()
	res, err := client.Get(h.baseURL + path)
	if err != nil {
		h.t.Fatalf("GET %s: %v", path, err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		h.t.Fatalf("GET %s: read body: %v", path, err)
	}
	return &Response{t: h.t, Status: res.StatusCode, Body: body}
}

func (r *Response) ExpectStatus(want int) {
	r.t.Helper()
	if r.Status != want {
		r.t.Fatalf("status = %d, want %d; body: %s", r.Status, want, r.Body)
	}
}

// ExpectErrorCode asserts the body is the standard error envelope with code.
// Tests match on code only; message is free text.
func (r *Response) ExpectErrorCode(code string) {
	r.t.Helper()
	var env struct {
		Error *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(r.Body, &env); err != nil || env.Error == nil {
		r.t.Fatalf("body is not an error envelope: %s", r.Body)
	}
	if env.Error.Code != code {
		r.t.Fatalf("error.code = %q, want %q; body: %s", env.Error.Code, code, r.Body)
	}
}

// ExpectJSONField asserts a top-level string field of a JSON object body.
func (r *Response) ExpectJSONField(key, want string) {
	r.t.Helper()
	var obj map[string]any
	if err := json.Unmarshal(r.Body, &obj); err != nil {
		r.t.Fatalf("body is not a JSON object: %v; body: %s", err, r.Body)
	}
	if got, _ := obj[key].(string); got != want {
		r.t.Fatalf("%s = %q, want %q; body: %s", key, got, want, r.Body)
	}
}
