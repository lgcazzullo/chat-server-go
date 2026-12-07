// Package driver is the typed, actor-level API e2e tests are written against
// (ADR-0011). It is the only place that knows the wire format, so a change to
// a request or response shape touches the driver and not every test.
//
// High-level actions (Driver and User methods) assert their success status
// themselves and return typed results, so journey tests never see HTTP.
// Contract tests that check status codes, error codes or raw bodies use API.
package driver

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/luiscazzullo/chat-server/test/e2e"
)

// DefaultPassword is the password RegisterVerified gives every Usuario.
const DefaultPassword = "correct horse battery"

// Driver drives one isolated server. H is exposed for tests that need the
// clock or the captured mail; API for contract tests that need raw HTTP.
type Driver struct {
	t   *testing.T
	H   *e2e.H
	API API
}

// New starts a fresh, isolated server for the test, built with opts.
func New(t *testing.T, opts ...e2e.Option) *Driver {
	t.Helper()
	h := e2e.New(t, opts...)
	return &Driver{t: t, H: h, API: API{t: t, h: h}}
}

// Register registers a Usuario as a visitor.
func (d *Driver) Register(email, username, password string) {
	d.t.Helper()
	d.API.Register(email, username, password).ExpectStatus(http.StatusAccepted)
}

// VerifyFromMail presents the token of the latest verification mail sent to email.
func (d *Driver) VerifyFromMail(email string) {
	d.t.Helper()
	d.API.VerifyEmail(d.LatestVerificationToken(email)).ExpectStatus(http.StatusNoContent)
}

// ResendVerification asks for a new verification mail.
func (d *Driver) ResendVerification(email string) {
	d.t.Helper()
	d.API.ResendVerification(email).ExpectStatus(http.StatusAccepted)
}

// RegisterVerified registers username (with email username@example.com and
// DefaultPassword), verifies its email and logs it in.
func (d *Driver) RegisterVerified(username string) *User {
	d.t.Helper()
	email := username + "@example.com"
	d.Register(email, username, DefaultPassword)
	d.VerifyFromMail(email)
	return d.Login(email, DefaultPassword)
}

// Login starts a new Sesión and returns the Usuario acting through it.
func (d *Driver) Login(email, password string) *User {
	d.t.Helper()
	res := d.API.Login(email, password)
	res.ExpectStatus(http.StatusOK)
	return &User{d: d, Email: email, Password: password, Session: d.decodeSession(res)}
}

// TryLogin attempts a login and reports whether it succeeded, without
// failing the test when it does not: for races where either outcome is valid.
func (d *Driver) TryLogin(email, password string) (*User, bool) {
	d.t.Helper()
	res := d.API.Login(email, password)
	if res.Status != http.StatusOK {
		return nil, false
	}
	return &User{d: d, Email: email, Password: password, Session: d.decodeSession(res)}, true
}

// decodeSession reads the token pair that login and refresh answer with.
func (d *Driver) decodeSession(res *e2e.Response) Session {
	d.t.Helper()
	var body struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		SessionID    string `json:"session_id"`
	}
	decode(d.t, res, &body)
	return Session{ID: body.SessionID, AccessToken: body.AccessToken, RefreshToken: body.RefreshToken}
}

// LatestVerificationToken returns the token of the latest verification mail
// sent to email, failing the test if there is none.
func (d *Driver) LatestVerificationToken(email string) string {
	d.t.Helper()
	tokens := d.VerificationTokens(email)
	if len(tokens) == 0 {
		d.t.Fatalf("no verification mail was sent to %s", email)
	}
	return tokens[len(tokens)-1]
}

// VerificationTokens returns the tokens of every verification mail sent to
// email, oldest first.
func (d *Driver) VerificationTokens(email string) []string {
	return d.H.Mailer.Tokens(email, e2e.MailVerifyEmail)
}

// ForgotPassword asks for a recovery mail.
func (d *Driver) ForgotPassword(email string) {
	d.t.Helper()
	d.API.ForgotPassword(email).ExpectStatus(http.StatusAccepted)
}

// ResetFromMail defines newPassword with the token of the latest recovery
// mail sent to email.
func (d *Driver) ResetFromMail(email, newPassword string) {
	d.t.Helper()
	d.API.ResetPassword(d.LatestRecoveryToken(email), newPassword).ExpectStatus(http.StatusNoContent)
}

// LatestRecoveryToken returns the token of the latest recovery mail sent to
// email, failing the test if there is none.
func (d *Driver) LatestRecoveryToken(email string) string {
	d.t.Helper()
	tokens := d.RecoveryTokens(email)
	if len(tokens) == 0 {
		d.t.Fatalf("no recovery mail was sent to %s", email)
	}
	return tokens[len(tokens)-1]
}

// RecoveryTokens returns the tokens of every recovery mail sent to email,
// oldest first.
func (d *Driver) RecoveryTokens(email string) []string {
	return d.H.Mailer.Tokens(email, e2e.MailResetPassword)
}

// ReceivedRegistrationNotice reports whether email's owner was warned that
// someone tried to register with it.
func (d *Driver) ReceivedRegistrationNotice(email string) bool {
	return len(d.H.Mailer.Of(email, e2e.MailRegistrationAttempt)) > 0
}

// RefreshRejected presents refreshToken and asserts the server refuses it as
// invalid. Unknown, expired, reused and revoked tokens all look alike to the
// client, so there is one rejection to check.
func (d *Driver) RefreshRejected(refreshToken string) {
	d.t.Helper()
	res := d.API.Refresh(refreshToken)
	res.ExpectStatus(http.StatusUnauthorized)
	res.ExpectErrorCode("invalid_refresh_token")
}

// RevokedSession is a SessionRevoked event as the test sees it.
type RevokedSession struct {
	SessionID string
	UserID    string
}

// RevokedSessions returns every Sesión revocation the server published, oldest first.
func (d *Driver) RevokedSessions() []RevokedSession {
	var out []RevokedSession
	for _, e := range d.H.Events.SessionsRevoked() {
		out = append(out, RevokedSession{SessionID: e.SessionID.String(), UserID: e.UserID.String()})
	}
	return out
}

// PublishedEvents returns how many events of any kind the server has
// published so far.
func (d *Driver) PublishedEvents() int {
	return d.H.Events.Count()
}

// Session is what a login hands the client.
type Session struct {
	ID           string
	AccessToken  string
	RefreshToken string
}

// User is a Usuario acting through one Sesión (one device).
type User struct {
	d        *Driver
	Email    string
	Password string
	Session  Session
}

// Profile is a Usuario's own view of itself.
type Profile struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

// PublicProfile is what any Usuario with a Sesión may see of another: never
// the Email de acceso (ADR-0002).
type PublicProfile struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

// Login starts another Sesión for the same Usuario, as from a second device.
func (u *User) Login() *User {
	u.d.t.Helper()
	return u.d.Login(u.Email, u.Password)
}

// Refresh redeems the Sesión's refresh token and replaces both tokens with
// the new pair, failing the test if the Sesión ID changes.
func (u *User) Refresh() {
	u.d.t.Helper()
	res := u.d.API.Refresh(u.Session.RefreshToken)
	res.ExpectStatus(http.StatusOK)
	next := u.d.decodeSession(res)
	if next.ID != u.Session.ID {
		u.d.t.Fatalf("refresh moved the Sesión from %s to %s", u.Session.ID, next.ID)
	}
	u.Session = next
}

// Logout ends the Sesión the Usuario acts through.
func (u *User) Logout() {
	u.d.t.Helper()
	u.d.API.Logout(u.Session.AccessToken).ExpectStatus(http.StatusNoContent)
}

// LogoutAll ends every Sesión of the Usuario, this one included.
func (u *User) LogoutAll() {
	u.d.t.Helper()
	u.d.API.LogoutAll(u.Session.AccessToken).ExpectStatus(http.StatusNoContent)
}

// ChangePassword replaces the Usuario's password, presenting the current one.
// It ends every Sesión of the Usuario, this one included, so the User keeps
// its now unusable Session; Login starts a new one with the new password.
func (u *User) ChangePassword(newPassword string) {
	u.d.t.Helper()
	u.d.API.ChangePassword(u.Session.AccessToken, u.Password, newPassword).ExpectStatus(http.StatusNoContent)
	u.Password = newPassword
}

// Me returns the Usuario's own profile.
func (u *User) Me() Profile {
	u.d.t.Helper()
	res := u.d.API.Me(u.Session.AccessToken)
	res.ExpectStatus(http.StatusOK)
	var p Profile
	decode(u.d.t, res, &p)
	return p
}

// Lookup resolves the Usuario whose Username is username, failing the test
// if there is none.
func (u *User) Lookup(username string) PublicProfile {
	u.d.t.Helper()
	res := u.d.API.Lookup(u.Session.AccessToken, username)
	res.ExpectStatus(http.StatusOK)
	var p PublicProfile
	decode(u.d.t, res, &p)
	return p
}

// API issues raw requests and returns the responses unchecked, for contract tests.
type API struct {
	t *testing.T
	h *e2e.H
}

func (a API) Register(email, username, password string) *e2e.Response {
	a.t.Helper()
	return a.h.Post("/auth/register", map[string]string{
		"email":    email,
		"username": username,
		"password": password,
	})
}

func (a API) VerifyEmail(token string) *e2e.Response {
	a.t.Helper()
	return a.h.Post("/auth/verify-email", map[string]string{"token": token})
}

func (a API) ResendVerification(email string) *e2e.Response {
	a.t.Helper()
	return a.h.Post("/auth/resend-verification", map[string]string{"email": email})
}

func (a API) Login(email, password string) *e2e.Response {
	a.t.Helper()
	return a.h.Post("/auth/login", map[string]string{"email": email, "password": password})
}

// LoginForwardedFor logs in as if through a proxy, for the client at forwardedFor.
func (a API) LoginForwardedFor(forwardedFor, email, password string) *e2e.Response {
	a.t.Helper()
	return a.h.PostForwardedFor("/auth/login", forwardedFor, map[string]string{"email": email, "password": password})
}

func (a API) Refresh(refreshToken string) *e2e.Response {
	a.t.Helper()
	return a.h.Post("/auth/refresh", map[string]string{"refresh_token": refreshToken})
}

func (a API) ForgotPassword(email string) *e2e.Response {
	a.t.Helper()
	return a.h.Post("/auth/forgot-password", map[string]string{"email": email})
}

func (a API) ResetPassword(token, newPassword string) *e2e.Response {
	a.t.Helper()
	return a.h.Post("/auth/reset-password", map[string]string{"token": token, "new_password": newPassword})
}

// Logout calls POST /auth/logout with accessToken as Bearer.
func (a API) Logout(accessToken string) *e2e.Response {
	a.t.Helper()
	return a.LogoutWithAuthorization("Bearer " + accessToken)
}

// LogoutWithAuthorization calls POST /auth/logout with authorization as the
// verbatim Authorization header; empty sends none.
func (a API) LogoutWithAuthorization(authorization string) *e2e.Response {
	a.t.Helper()
	return a.h.PostWithAuthorization("/auth/logout", authorization)
}

// LogoutAll calls POST /auth/logout-all with accessToken as Bearer.
func (a API) LogoutAll(accessToken string) *e2e.Response {
	a.t.Helper()
	return a.LogoutAllWithAuthorization("Bearer " + accessToken)
}

// LogoutAllWithAuthorization calls POST /auth/logout-all with authorization
// as the verbatim Authorization header; empty sends none.
func (a API) LogoutAllWithAuthorization(authorization string) *e2e.Response {
	a.t.Helper()
	return a.h.PostWithAuthorization("/auth/logout-all", authorization)
}

// ChangePassword calls POST /auth/change-password with accessToken as Bearer.
func (a API) ChangePassword(accessToken, currentPassword, newPassword string) *e2e.Response {
	a.t.Helper()
	return a.ChangePasswordWithAuthorization("Bearer "+accessToken, currentPassword, newPassword)
}

// ChangePasswordWithAuthorization calls POST /auth/change-password with
// authorization as the verbatim Authorization header; empty sends none.
func (a API) ChangePasswordWithAuthorization(authorization, currentPassword, newPassword string) *e2e.Response {
	a.t.Helper()
	return a.h.PostJSONWithAuthorization("/auth/change-password", authorization, map[string]string{
		"current_password": currentPassword,
		"new_password":     newPassword,
	})
}

// Me calls GET /me with accessToken as Bearer.
func (a API) Me(accessToken string) *e2e.Response {
	a.t.Helper()
	return a.MeWithAuthorization("Bearer " + accessToken)
}

// MeWithAuthorization calls GET /me with authorization as the verbatim
// Authorization header; empty sends none.
func (a API) MeWithAuthorization(authorization string) *e2e.Response {
	a.t.Helper()
	return a.h.GetWithAuthorization("/me", authorization)
}

// Lookup calls GET /users/:username with accessToken as Bearer.
func (a API) Lookup(accessToken, username string) *e2e.Response {
	a.t.Helper()
	return a.LookupWithAuthorization("Bearer "+accessToken, username)
}

// LookupWithAuthorization calls GET /users/:username with authorization as
// the verbatim Authorization header; empty sends none.
func (a API) LookupWithAuthorization(authorization, username string) *e2e.Response {
	a.t.Helper()
	return a.h.GetWithAuthorization("/users/"+url.PathEscape(username), authorization)
}

func decode(t *testing.T, res *e2e.Response, dst any) {
	t.Helper()
	if err := json.Unmarshal(res.Body, dst); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, res.Body)
	}
}

// FriendRequest is an open Solicitud de amistad as its sender sees it: always
// pending, since a Rechazo silencioso is never revealed (ADR-0006).
type FriendRequest struct {
	ID        string        `json:"id"`
	To        PublicProfile `json:"to"`
	Status    string        `json:"status"`
	CreatedAt time.Time     `json:"created_at"`
}

// SendFriendRequest sends a Solicitud de amistad to to, failing the test unless
// the server creates it.
func (u *User) SendFriendRequest(to *User) FriendRequest {
	u.d.t.Helper()
	res := u.d.API.SendFriendRequest(u.Session.AccessToken, to.Me().ID)
	res.ExpectStatus(http.StatusCreated)
	var r FriendRequest
	decode(u.d.t, res, &r)
	return r
}

// ResendFriendRequest sends again to to the Solicitud u already has open
// with them, failing the test unless the server answers 200 with it, as
// pending, without creating another.
func (u *User) ResendFriendRequest(to *User) FriendRequest {
	u.d.t.Helper()
	return sendExpecting200[FriendRequest](u, to)
}

// RequestBack sends a Solicitud to to, who already has one open with u,
// failing the test unless it forms the Amistad (Solicitud cruzada).
func (u *User) RequestBack(to *User) Friendship {
	u.d.t.Helper()
	return sendExpecting200[Friendship](u, to)
}

// sendExpecting200 sends a Solicitud from u to to, requires 200 and decodes
// the body as T: what the pair already had open decides which T it is.
func sendExpecting200[T any](u *User, to *User) T {
	u.d.t.Helper()
	res := u.d.API.SendFriendRequest(u.Session.AccessToken, to.Me().ID)
	res.ExpectStatus(http.StatusOK)
	var out T
	decode(u.d.t, res, &out)
	return out
}

// SendFriendRequest calls POST /friend-requests for userID with accessToken as Bearer.
func (a API) SendFriendRequest(accessToken, userID string) *e2e.Response {
	a.t.Helper()
	return a.SendFriendRequestWithAuthorization("Bearer "+accessToken, map[string]string{"user_id": userID})
}

// SendFriendRequestWithAuthorization calls POST /friend-requests with body
// encoded as JSON and authorization as the verbatim Authorization header;
// empty sends none.
func (a API) SendFriendRequestWithAuthorization(authorization string, body any) *e2e.Response {
	a.t.Helper()
	return a.h.PostJSONWithAuthorization("/friend-requests", authorization, body)
}

// Friendship is an Amistad as one of its two Usuarios sees it: the other
// Usuario and the moment they became friends.
type Friendship struct {
	User  PublicProfile `json:"user"`
	Since time.Time     `json:"since"`
}

// Accept accepts r, a Solicitud sent to u, failing the test unless it forms
// the Amistad.
func (u *User) Accept(r FriendRequest) Friendship {
	u.d.t.Helper()
	res := u.d.API.AcceptFriendRequest(u.Session.AccessToken, r.ID)
	res.ExpectStatus(http.StatusOK)
	var f Friendship
	decode(u.d.t, res, &f)
	return f
}

// MakeFriends makes a and b friends: a sends a Solicitud and b accepts it.
func (d *Driver) MakeFriends(a, b *User) Friendship {
	d.t.Helper()
	return b.Accept(a.SendFriendRequest(b))
}

// AcceptFriendRequest calls POST /friend-requests/:id/accept with accessToken as Bearer.
func (a API) AcceptFriendRequest(accessToken, requestID string) *e2e.Response {
	a.t.Helper()
	return a.h.PostWithAuthorization("/friend-requests/"+url.PathEscape(requestID)+"/accept", "Bearer "+accessToken)
}

// Reject rejects r, a Solicitud sent to u, failing the test unless the
// server answers 204. Its sender is never told (Rechazo silencioso).
func (u *User) Reject(r FriendRequest) {
	u.d.t.Helper()
	u.d.API.RejectFriendRequest(u.Session.AccessToken, r.ID).ExpectStatus(http.StatusNoContent)
}

// RejectFriendRequest calls POST /friend-requests/:id/reject with accessToken as Bearer.
func (a API) RejectFriendRequest(accessToken, requestID string) *e2e.Response {
	a.t.Helper()
	return a.h.PostWithAuthorization("/friend-requests/"+url.PathEscape(requestID)+"/reject", "Bearer "+accessToken)
}

// Cancel cancels r, a Solicitud u sent, failing the test unless the server
// answers 204. It works whether r is pending or was rejected in silence.
func (u *User) Cancel(r FriendRequest) {
	u.d.t.Helper()
	u.d.API.CancelFriendRequest(u.Session.AccessToken, r.ID).ExpectStatus(http.StatusNoContent)
}

// CancelFriendRequest calls DELETE /friend-requests/:id with accessToken as Bearer.
func (a API) CancelFriendRequest(accessToken, requestID string) *e2e.Response {
	a.t.Helper()
	return a.h.DeleteWithAuthorization("/friend-requests/"+url.PathEscape(requestID), "Bearer "+accessToken)
}

// Unfriend ends u's Amistad with friend, failing the test unless the server
// answers 204. friend is never told (ADR-0006).
func (u *User) Unfriend(friend *User) {
	u.d.t.Helper()
	u.d.API.Unfriend(u.Session.AccessToken, friend.Me().ID).ExpectStatus(http.StatusNoContent)
}

// Unfriend calls DELETE /friends/:user_id with accessToken as Bearer.
func (a API) Unfriend(accessToken, userID string) *e2e.Response {
	a.t.Helper()
	return a.h.DeleteWithAuthorization("/friends/"+url.PathEscape(userID), "Bearer "+accessToken)
}

// Page is one page of a list, newest first. NextCursor is empty on the last page.
type Page[T any] struct {
	Items      []T
	NextCursor string
}

// FriendsPage returns the page of u's Amistades that cursor names; empty
// names the first.
func (u *User) FriendsPage(cursor string) Page[Friendship] {
	u.d.t.Helper()
	return listPage[Friendship](u.d.t, u.d.API.Friends(u.Session.AccessToken, cursor))
}

// Friends returns every Amistad of u, newest first, walking every page.
func (u *User) Friends() []Friendship {
	u.d.t.Helper()
	return walk(u.d.t, u.FriendsPage)
}

// Friends calls GET /friends with accessToken as Bearer; a non-empty cursor
// is sent as ?cursor=.
func (a API) Friends(accessToken, cursor string) *e2e.Response {
	a.t.Helper()
	return a.h.GetWithAuthorization(withCursor("/friends", cursor), "Bearer "+accessToken)
}

func withCursor(path, cursor string) string {
	if cursor == "" {
		return path
	}
	return path + "?cursor=" + url.QueryEscape(cursor)
}

// listPage decodes a 200 list response, {items, next_cursor}.
func listPage[T any](t *testing.T, res *e2e.Response) Page[T] {
	t.Helper()
	res.ExpectStatus(http.StatusOK)
	var body struct {
		Items      []T     `json:"items"`
		NextCursor *string `json:"next_cursor"`
	}
	decode(t, res, &body)
	if body.Items == nil {
		t.Fatalf("list has no items array: %s", res.Body)
	}
	p := Page[T]{Items: body.Items}
	if body.NextCursor != nil {
		if *body.NextCursor == "" {
			t.Fatalf("next_cursor is empty, want null on the last page: %s", res.Body)
		}
		p.NextCursor = *body.NextCursor
	}
	return p
}

// maxPages bounds walk, so a cursor that never ends fails the test.
const maxPages = 1000

// walk follows the cursors from the first page to the last and returns
// every item, in the order the pages give them.
func walk[T any](t *testing.T, page func(cursor string) Page[T]) []T {
	t.Helper()
	all := []T{}
	cursor := ""
	for range maxPages {
		p := page(cursor)
		all = append(all, p.Items...)
		if p.NextCursor == "" {
			return all
		}
		cursor = p.NextCursor
	}
	t.Fatalf("list did not end after %d pages", maxPages)
	return nil
}

// ReceivedRequest is a pending Solicitud de amistad as its recipient sees it.
type ReceivedRequest struct {
	ID        string        `json:"id"`
	From      PublicProfile `json:"from"`
	CreatedAt time.Time     `json:"created_at"`
}

// IncomingPage returns the page of the Solicitudes pending for u that
// cursor names; empty names the first.
func (u *User) IncomingPage(cursor string) Page[ReceivedRequest] {
	u.d.t.Helper()
	return listPage[ReceivedRequest](u.d.t, u.d.API.Incoming(u.Session.AccessToken, cursor))
}

// Incoming returns every Solicitud pending for u, newest first.
func (u *User) Incoming() []ReceivedRequest {
	u.d.t.Helper()
	return walk(u.d.t, u.IncomingPage)
}

// OutgoingPage returns the page of the open Solicitudes u sent that cursor
// names; empty names the first.
func (u *User) OutgoingPage(cursor string) Page[FriendRequest] {
	u.d.t.Helper()
	return listPage[FriendRequest](u.d.t, u.d.API.Outgoing(u.Session.AccessToken, cursor))
}

// Outgoing returns every open Solicitud u sent, newest first.
func (u *User) Outgoing() []FriendRequest {
	u.d.t.Helper()
	return walk(u.d.t, u.OutgoingPage)
}

// Incoming calls GET /friend-requests/incoming with accessToken as Bearer; a
// non-empty cursor is sent as ?cursor=.
func (a API) Incoming(accessToken, cursor string) *e2e.Response {
	a.t.Helper()
	return a.h.GetWithAuthorization(withCursor("/friend-requests/incoming", cursor), "Bearer "+accessToken)
}

// Outgoing calls GET /friend-requests/outgoing with accessToken as Bearer; a
// non-empty cursor is sent as ?cursor=.
func (a API) Outgoing(accessToken, cursor string) *e2e.Response {
	a.t.Helper()
	return a.h.GetWithAuthorization(withCursor("/friend-requests/outgoing", cursor), "Bearer "+accessToken)
}
