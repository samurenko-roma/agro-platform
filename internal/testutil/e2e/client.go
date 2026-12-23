//go:build integration

package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samurenkoroma/agro-platform/internal/bootstrap"
	configs "github.com/samurenkoroma/agro-platform/internal/shared/config"
	dbtest "github.com/samurenkoroma/agro-platform/internal/testutil/postgres"
	rabbitmqtest "github.com/samurenkoroma/agro-platform/internal/testutil/rabbitmq"
	"github.com/samurenkoroma/agro-platform/pkg/logger"
)

// Envelope — стандартный конверт ответов.
type Envelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data,omitempty"`
	Error   *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// Client — HTTP-клиент поверх httptest.Server.
type Client struct {
	t           *testing.T
	server      *httptest.Server
	httpClient  *http.Client
	accessToken string
}

func NewClientWithDB(t *testing.T, db *dbtest.TestDB, modules ...string) *Client {
	t.Helper()
	handler := buildApp(t, db.Pool, db.DSN, false)
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return &Client{t: t, server: srv, httpClient: &http.Client{Timeout: 10 * time.Second}}
}

func NewClient(t *testing.T, modules ...string) *Client {
	return newClient(t, false, modules...)
}

func NewInMemoryClient(t *testing.T, modules ...string) *Client {
	return newClient(t, true, modules...)
}

func newClient(t *testing.T, inMemory bool, modules ...string) *Client {
	t.Helper()

	var pool *pgxpool.Pool
	var dsn string

	if !inMemory {
		db := dbtest.NewTestDB(t, modules...)
		pool, dsn = db.Pool, db.DSN
	}
	handler := buildApp(t, pool, dsn, inMemory)

	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	return &Client{
		t:          t,
		server:     srv,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func buildApp(t *testing.T, pool *pgxpool.Pool, dsn string, inMemory bool) http.Handler {
	t.Helper()

	conf := &configs.Config{
		UseInMemory: inMemory,
		Db:          configs.DbConfig{Dsn: dsn},
		Auth: configs.AuthConfig{
			Secret:     "test-secret-key-for-e2e-at-least-32-bytes!!", // ≥32
			AccessTTL:  time.Hour,
			RefreshTTL: 24 * time.Hour,
			Issuer:     "agro-platform-test",
		},
		Server:   configs.ServerConfig{ApiPort: ":0"},
		Logger:   configs.LoggerConfig{Level: "error"},
		RabbitMQ: rabbitmqtest.NewTestRabbitMQ(t),
	}

	ctx := logger.WithContext(context.Background(), logger.New(conf.Logger, nil))

	app, err := bootstrap.Build(ctx, pool, conf)
	if err != nil {
		t.Fatalf("bootstrap.Build: %v", err)
	}
	return app.HTTPHandler
}

// SetupOrg регистрирует пользователя, создаёт организацию, переключается на неё.
// После вызова клиент авторизован с валидным organization_id в токене.
func (c *Client) SetupOrg(t *testing.T, email, username, password, orgName string) string {
	t.Helper()

	if env := c.PostPublic("/auth/register", map[string]any{
		"email": email, "username": username, "password": password,
		"first_name": "Test", "last_name": "User",
	}); !env.Success {
		t.Fatalf("register: %+v", env.Error)
	}

	loginEnv := c.PostPublic("/auth/login", map[string]any{
		"email": email, "password": password,
	})
	if !loginEnv.Success {
		t.Fatalf("login: %+v", loginEnv.Error)
	}
	c.accessToken = extractToken(loginEnv.Data)

	createEnv := c.Command("account.organization.create", map[string]any{"name": orgName, "location": map[string]any{
		"type":        "Point",
		"coordinates": []float64{30.0, 45.9},
	}})
	if !createEnv.Success {
		t.Logf("data: %s", string(createEnv.Data))
		t.Fatalf("create_organization: %+v", createEnv.Error)
	}
	// DTO отдаёт {id, name}
	var orgData struct {
		ID string `json:"id"`
	}
	json.Unmarshal(createEnv.Data, &orgData)
	if orgData.ID == "" {
		t.Fatalf("create_organization returned empty id, data=%s", string(createEnv.Data))
	}

	switchEnv := c.Command("account.organization.switch", map[string]any{
		"organizationId": orgData.ID,
	})
	if !switchEnv.Success {
		t.Fatalf("switch_organization: %+v", switchEnv.Error)
	}
	c.accessToken = extractToken(switchEnv.Data)

	return orgData.ID
}

func extractToken(data json.RawMessage) string {
	var d struct {
		TokenPair struct {
			AccessToken string `json:"accessToken"`
		} `json:"tokenPair"`
	}
	json.Unmarshal(data, &d)
	return d.TokenPair.AccessToken
}

// Command бьёт POST /api/commands {"command": name, "data": data}.
func (c *Client) Command(name string, data any) Envelope {
	return c.postAuthed(fmt.Sprintf("/api/commands/%s", name), data)
}

func (c *Client) Query(name string, data any) Envelope {
	return c.postAuthed(fmt.Sprintf("/api/queries/%s", name), data)
}

// PostWithoutAuth отправляет запрос без токена авторизации.
// Нужен для проверки, что middleware возвращает 401.
func (c *Client) PostWithoutAuth(path string, body any) (int, Envelope) {
	return c.doRequest(path, body, "")
}

func (c *Client) PostPublic(path string, body any) Envelope {
	_, env := c.doRequest(path, body, "")
	return env
}
func (c *Client) PostPublicRaw(path string, body any) (int, Envelope) {
	return c.doRequest(path, body, "")
}
func (c *Client) SetAccessToken(token string) { c.accessToken = token }

func (c *Client) postAuthed(path string, body any) Envelope {
	if c.accessToken == "" {
		c.t.Fatal("postAuthed: no access token (call SetupOrg first)")
	}
	_, env := c.doRequest(path, body, c.accessToken)
	return env
}

func (c *Client) doRequest(path string, body any, token string) (int, Envelope) {
	c.t.Helper()

	raw, err := json.Marshal(body)
	if err != nil {
		c.t.Fatalf("marshal: %v", err)
	}

	req, err := http.NewRequest(http.MethodPost, c.server.URL+path, bytes.NewReader(raw))
	if err != nil {
		c.t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.t.Fatalf("do request to %s: %v", path, err)
	}
	defer resp.Body.Close()

	var env Envelope
	json.NewDecoder(resp.Body).Decode(&env)
	return resp.StatusCode, env
}
