//go:build integration

package account_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samurenkoroma/agro-platform/internal/testutil/e2e"
)

type orgInfo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	RoleName string `json:"roleName"`
}

type meResponse struct {
	CurrentOrgID  string    `json:"currentOrgId"`
	Organizations []orgInfo `json:"organizations"`
	User          struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
		Role  string `json:"role"`
	} `json:"user"`
}

func TestE2E_Account_Me_AfterSetupOrg(t *testing.T) {
	c := e2e.NewClient(t, "all")
	c.SetupOrg(t, "me@example.com", "me", "secret123", "Моя ферма")

	env := c.Query("account.me", map[string]any{})
	if !env.Success {
		t.Fatalf("me: %+v", env.Error)
	}
	var me meResponse
	if err := json.Unmarshal(env.Data, &me); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if me.User.Email != "me@example.com" {
		t.Errorf("user.email: got %q", me.User.Email)
	}
	if me.CurrentOrgID == "" {
		t.Error("expected non-empty currentOrgId")
	}
	if len(me.Organizations) != 2 {
		t.Errorf("expected 2 organization, got %d", len(me.Organizations))
	}
	if me.Organizations[0].Name != "Моя ферма" {
		t.Errorf("org name: got %q", me.Organizations[0].Name)
	}
}

func TestE2E_Account_Me_Unauthorized(t *testing.T) {
	c := e2e.NewClient(t, "all")
	status, env := c.PostWithoutAuth("/api/queries/account.me", map[string]any{})
	if status != http.StatusUnauthorized {
		t.Errorf("status: got %d, want 401", status)
	}
	if env.Success {
		t.Error("expected success=false")
	}
}

func TestE2E_Org_Create_Success(t *testing.T) {
	c := e2e.NewClient(t, "all")
	c.SetupOrg(t, "orgcreate@example.com", "orgcreate", "secret123", "Первая")

	env := c.Command("account.organization.create", map[string]any{"name": "Вторая ферма"})
	if !env.Success {
		t.Fatalf("create org: %+v", env.Error)
	}
	var org orgInfo
	json.Unmarshal(env.Data, &org)
	if org.ID == "" {
		t.Errorf("expected non-empty org id, data=%s", string(env.Data))
	}
	if org.Name != "Вторая ферма" {
		t.Errorf("name: got %q", org.Name)
	}
}

func TestE2E_Org_Create_EmptyName_ValidationError(t *testing.T) {
	c := e2e.NewClient(t, "all")
	c.SetupOrg(t, "orgempty@example.com", "orgempty", "secret123", "Ферма")

	env := c.Command("account.organization.create", map[string]any{"name": ""})
	if env.Success {
		t.Fatal("expected validation error for empty name")
	}
}

func TestE2E_Org_Create_WithLocation(t *testing.T) {
	c := e2e.NewClient(t, "all")
	c.SetupOrg(t, "orgloc@example.com", "orgloc", "secret123", "Ферма")

	env := c.Command("account.organization.create", map[string]any{
		"name": "С локацией",
		"location": map[string]any{
			"type":        "Point",
			"coordinates": []float64{30.5, 45.9},
		},
	})
	if !env.Success {
		t.Fatalf("create org with location: %+v", env.Error)
	}
}

func TestE2E_Org_Switch_ToOwnOrg(t *testing.T) {
	c := e2e.NewClient(t, "all")
	// SetupOrg уже создаёт и переключается на организацию.
	c.SetupOrg(t, "switch@example.com", "switch", "secret123", "Первая")
	// Создадим вторую и переключимся на неё.
	env := c.Command("account.organization.create", map[string]any{"name": "Вторая"})
	var org orgInfo
	json.Unmarshal(env.Data, &org)

	switchEnv := c.Command("account.organization.switch", map[string]any{
		"organizationId": org.ID,
	})
	if !switchEnv.Success {
		t.Fatalf("switch: %+v", switchEnv.Error)
	}
	var res struct {
		TokenPair struct {
			AccessToken string `json:"accessToken"`
		} `json:"tokenPair"`
		CurrentOrg orgInfo `json:"currentOrg"`
	}
	json.Unmarshal(switchEnv.Data, &res)
	if res.TokenPair.AccessToken == "" {
		t.Error("expected non-empty accessToken after switch")
	}
	if res.CurrentOrg.ID != org.ID {
		t.Errorf("currentOrg.id: got %q, want %q", res.CurrentOrg.ID, org.ID)
	}
}

func TestE2E_Org_Switch_NoMembership_Returns403(t *testing.T) {
	c := e2e.NewClient(t, "all")
	c.SetupOrg(t, "nomembership@example.com", "nomembership", "secret123", "Ферма")

	env := c.Command("account.organization.switch", map[string]any{
		"organizationId": "11111111-1111-1111-1111-111111111111",
	})
	if env.Success {
		t.Fatal("expected 403 for non-membership org")
	}
}

func TestE2E_Org_Switch_Unauthorized_Returns401(t *testing.T) {
	c := e2e.NewClient(t, "all")
	status, env := c.PostWithoutAuth("/api/commands/account.organization.switch", map[string]any{
		"organizationId": "11111111-1111-1111-1111-111111111111",
	})
	if status != http.StatusUnauthorized {
		t.Errorf("status: got %d, want 401", status)
	}
	if env.Success {
		t.Error("expected success=false")
	}
}
