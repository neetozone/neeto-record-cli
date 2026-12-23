package commands

import (
	"encoding/json/v2"
	"reflect"
	"testing"
)

func teamMemberCreateBody(t *testing.T, args ...string) map[string]interface{} {
	t.Helper()
	req := runCommand(t, `{"message":"Invited"}`,
		append([]string{"team-members", "create", "--email", "oliver@example.com"}, args...)...)
	var body map[string]interface{}
	if err := json.Unmarshal([]byte(req.body), &body); err != nil {
		t.Fatal(err)
	}
	return body
}

func TestTeamMembersCreateSendsNoRoleWhenNoneIsGiven(t *testing.T) {
	want := map[string]interface{}{
		"emails":                []interface{}{"oliver@example.com"},
		"invited_by":            "",
		"send_invitation_email": true,
	}
	if body := teamMemberCreateBody(t); !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}

func TestTeamMembersCreateSendsTheGivenRole(t *testing.T) {
	if body := teamMemberCreateBody(t, "--role", "Admin"); body["organization_role"] != "Admin" {
		t.Errorf("organization_role = %v", body["organization_role"])
	}
}
