// Package authtest provides an in-memory authentication fake.
package authtest

import (
	"context"
	"fmt"
	"sync"

	"github.com/skolldire/go-engine/aws/auth"
	"github.com/skolldire/go-engine/aws/core"
)

type account struct {
	password  string
	confirmed bool
}

// Authenticator implements the authentication port with test-only credentials.
type Authenticator struct {
	mu     sync.Mutex
	users  map[string]account
	tokens map[string]string
	next   int
}

// New creates an empty fake.
func New() *Authenticator {
	return &Authenticator{users: make(map[string]account), tokens: make(map[string]string)}
}

func check(ctx context.Context) error {
	if ctx == nil {
		return core.ErrInvalidInput
	}
	return ctx.Err()
}

// SignUp adds an unconfirmed user.
func (a *Authenticator) SignUp(ctx context.Context, user, password string, _ map[string]string) (string, error) {
	if err := check(ctx); err != nil {
		return "", err
	}
	if user == "" || password == "" {
		return "", core.ErrInvalidInput
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, ok := a.users[user]; ok {
		return "", core.ErrAlreadyExists
	}
	a.users[user] = account{password: password}
	return user, nil
}

// ConfirmSignUp confirms the user when the test supplies a nonempty code.
func (a *Authenticator) ConfirmSignUp(ctx context.Context, user, code string) error {
	if err := check(ctx); err != nil {
		return err
	}
	if code == "" {
		return core.ErrInvalidInput
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	value, ok := a.users[user]
	if !ok {
		return core.ErrNotFound
	}
	value.confirmed = true
	a.users[user] = value
	return nil
}

// SignIn returns fake tokens for a confirmed account.
func (a *Authenticator) SignIn(ctx context.Context, user, password string) (auth.Result, error) {
	if err := check(ctx); err != nil {
		return auth.Result{}, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	value, ok := a.users[user]
	if !ok || !value.confirmed || value.password != password {
		return auth.Result{}, core.ErrAccessDenied
	}
	tokens := a.issue(user)
	return auth.Result{Tokens: &tokens}, nil
}

// Refresh rotates the fake tokens.
func (a *Authenticator) Refresh(ctx context.Context, token string) (auth.Tokens, error) {
	if err := check(ctx); err != nil {
		return auth.Tokens{}, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	user, ok := a.tokens["refresh:"+token]
	if !ok {
		return auth.Tokens{}, core.ErrAccessDenied
	}
	delete(a.tokens, "refresh:"+token)
	return a.issue(user), nil
}

// RespondMFA completes a test challenge with a nonempty session and code.
func (a *Authenticator) RespondMFA(ctx context.Context, challenge auth.Challenge, code string) (auth.Result, error) {
	if err := check(ctx); err != nil {
		return auth.Result{}, err
	}
	if challenge.Session == "" || code == "" {
		return auth.Result{}, core.ErrAccessDenied
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if account, ok := a.users[challenge.Username]; !ok || !account.confirmed {
		return auth.Result{}, core.ErrAccessDenied
	}
	tokens := a.issue(challenge.Username)
	return auth.Result{Tokens: &tokens}, nil
}

// ValidateToken returns the identity attached to a fake access token.
func (a *Authenticator) ValidateToken(ctx context.Context, token string) (auth.Claims, error) {
	if err := check(ctx); err != nil {
		return auth.Claims{}, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	user, ok := a.tokens["access:"+token]
	if !ok {
		return auth.Claims{}, core.ErrAccessDenied
	}
	return auth.Claims{Subject: user}, nil
}

func (a *Authenticator) issue(user string) auth.Tokens {
	a.next++
	t := auth.Tokens{Access: fmt.Sprintf("test-access-%d", a.next), Refresh: fmt.Sprintf("test-refresh-%d", a.next)}
	a.tokens["access:"+t.Access] = user
	a.tokens["refresh:"+t.Refresh] = user
	return t
}

// BeginMFA returns test enrollment details.
func (a *Authenticator) BeginMFA(ctx context.Context, challenge auth.Challenge) (auth.Enrollment, error) {
	if err := check(ctx); err != nil {
		return auth.Enrollment{}, err
	}
	if challenge.Kind != "MFA_SETUP" || challenge.Session == "" {
		return auth.Enrollment{}, core.ErrInvalidInput
	}
	return auth.Enrollment{Secret: "test-secret", Session: challenge.Session}, nil
}

// FinishMFA completes a test enrollment.
func (a *Authenticator) FinishMFA(ctx context.Context, challenge auth.Challenge, enrollment auth.Enrollment, code string) (auth.Result, error) {
	if enrollment.Session == "" || enrollment.Session != challenge.Session {
		return auth.Result{}, core.ErrInvalidInput
	}
	return a.RespondMFA(ctx, challenge, code)
}
