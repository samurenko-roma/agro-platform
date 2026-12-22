//go:build integration

package auth_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samurenkoroma/agro-platform/internal/testutil/e2e"
)

type tokenPair struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	ExpiresIn    int    `json:"expiresIn"`
}

type authResult struct {
	TokenPair tokenPair `json:"tokenPair"`
	User      struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
		Role  string `json:"role"`
	} `json:"user"`
	CurrentOrgID string `json:"currentOrgId"`
}

func TestE2E_Auth_Register_Success(t *testing.T) {
	c := e2e.NewClient(t, "iam")

	env := c.PostPublic("/auth/register", map[string]any{
		"email":      "new@example.com",
		"username":   "newuser",
		"password":   "secret123",
		"first_name": "New",
		"last_name":  "User",
	})
	if !env.Success {
		t.Fatalf("register: %+v", env.Error)
	}
	var res authResult
	if err := json.Unmarshal(env.Data, &res); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if res.TokenPair.AccessToken == "" {
		t.Error("expected non-empty accessToken")
	}
	if res.TokenPair.RefreshToken == "" {
		t.Error("expected non-empty refreshToken")
	}
	if res.User.Email != "new@example.com" {
		t.Errorf("email: got %q", res.User.Email)
	}
}

func TestE2E_Auth_Register_DuplicateEmail(t *testing.T) {
	c := e2e.NewClient(t, "iam")
	body := map[string]any{
		"email": "dup@example.com", "username": "dup", "password": "secret123",
		"first_name": "A", "last_name": "B",
	}
	if env := c.PostPublic("/auth/register", body); !env.Success {
		t.Fatalf("first register: %+v", env.Error)
	}

	status, env := c.PostPublicRaw("/auth/register", map[string]any{
		"email": "dup@example.com", "username": "dup2", "password": "secret123",
		"first_name": "A", "last_name": "B",
	})
	if env.Success {
		t.Fatal("expected duplicate email error, got success")
	}
	if status == http.StatusOK {
		t.Errorf("status: got 200 for duplicate, want 400/409")
	}
}

func TestE2E_Auth_Login_Success(t *testing.T) {
	c := e2e.NewClient(t, "iam")
	c.PostPublic("/auth/register", map[string]any{
		"email": "login@example.com", "username": "login", "password": "secret123",
		"first_name": "A", "last_name": "B",
	})

	env := c.PostPublic("/auth/login", map[string]any{
		"email": "login@example.com", "password": "secret123",
	})
	if !env.Success {
		t.Fatalf("login: %+v", env.Error)
	}
	var res authResult
	json.Unmarshal(env.Data, &res)
	if res.TokenPair.AccessToken == "" {
		t.Error("expected non-empty accessToken")
	}
	if res.User.Email != "login@example.com" {
		t.Errorf("email: got %q", res.User.Email)
	}
}

func TestE2E_Auth_Login_WrongPassword(t *testing.T) {
	c := e2e.NewClient(t, "iam")
	c.PostPublic("/auth/register", map[string]any{
		"email": "wrongpw@example.com", "username": "wrongpw", "password": "secret123",
		"first_name": "A", "last_name": "B",
	})

	env := c.PostPublic("/auth/login", map[string]any{
		"email": "wrongpw@example.com", "password": "wrong",
	})
	if env.Success {
		t.Fatal("expected login error, got success")
	}
}

func TestE2E_Auth_Login_MissingFields(t *testing.T) {
	c := e2e.NewClient(t, "iam")
	env := c.PostPublic("/auth/login", map[string]any{"email": "x@example.com"})
	if env.Success {
		t.Fatal("expected validation error")
	}
}

func TestE2E_Auth_Refresh_Success(t *testing.T) {
	c := e2e.NewClient(t, "iam")
	reg := c.PostPublic("/auth/register", map[string]any{
		"email": "refresh@example.com", "username": "refresh", "password": "secret123",
		"first_name": "A", "last_name": "B",
	})
	var res authResult
	json.Unmarshal(reg.Data, &res)
	if res.TokenPair.RefreshToken == "" {
		t.Fatal("no refresh token from register")
	}

	env := c.PostPublic("/auth/refresh", map[string]any{
		"refreshToken": res.TokenPair.RefreshToken,
	})
	if !env.Success {
		t.Fatalf("refresh: %+v", env.Error)
	}
	var rr struct {
		TokenPair tokenPair `json:"tokenPair"`
	}
	json.Unmarshal(env.Data, &rr)
	if rr.TokenPair.AccessToken == "" {
		t.Error("expected non-empty accessToken after refresh")
	}
}

func TestE2E_Auth_Refresh_InvalidToken(t *testing.T) {
	c := e2e.NewClient(t, "iam")
	env := c.PostPublic("/auth/refresh", map[string]any{"refreshToken": "garbage"})
	if env.Success {
		t.Fatal("expected refresh error")
	}
}

func TestE2E_Auth_Logout_WithoutAuth_Returns401(t *testing.T) {
	c := e2e.NewClient(t, "iam")
	status, env := c.PostWithoutAuth("/auth/logout", map[string]any{"refresh_token": "x"})
	if status != http.StatusUnauthorized {
		t.Errorf("status: got %d, want 401", status)
	}
	if env.Success {
		t.Error("expected success=false")
	}
}

func TestE2E_Auth_Logout_WithAuth_Success(t *testing.T) {
	c := e2e.NewClient(t, "iam")
	reg := c.PostPublic("/auth/register", map[string]any{
		"email": "logout@example.com", "username": "logout", "password": "secret123",
		"first_name": "A", "last_name": "B",
	})
	var res authResult
	json.Unmarshal(reg.Data, &res)
	c.SetAccessToken(res.TokenPair.AccessToken)

	env := c.Command("auth.logout", map[string]any{"refresh_token": res.TokenPair.RefreshToken})
	if !env.Success {
		t.Fatalf("logout: %+v", env.Error)
	}
}
