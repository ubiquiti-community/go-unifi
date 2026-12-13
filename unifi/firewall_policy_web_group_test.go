package unifi

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestFirewallPolicyWebGroupID guards the domain-group reference on a policy.
// The controller returns web_group_id next to matching_target WEB and
// matching_target_type OBJECT. Without the field the struct drops it on a
// read-modify-write, and the update is refused with
// api.err.MissingFirewallDestinationWebGroupId.
func TestFirewallPolicyWebGroupID(t *testing.T) {
	const id = "d9879fb3-d20f-4431-99dc-fbde0cf0b11e"

	t.Run("destination marshal", func(t *testing.T) {
		b, err := json.Marshal(FirewallPolicyDestination{
			ZoneID:             "zone1",
			MatchingTarget:     "WEB",
			MatchingTargetType: "OBJECT",
			WebGroupID:         id,
		})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if want := `"web_group_id":"` + id + `"`; !strings.Contains(string(b), want) {
			t.Errorf("expected %s in %s", want, b)
		}
	})

	t.Run("source marshal", func(t *testing.T) {
		b, err := json.Marshal(FirewallPolicySource{
			ZoneID:             "zone1",
			MatchingTarget:     "WEB",
			MatchingTargetType: "OBJECT",
			WebGroupID:         id,
		})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if want := `"web_group_id":"` + id + `"`; !strings.Contains(string(b), want) {
			t.Errorf("expected %s in %s", want, b)
		}
	})

	t.Run("omitted when empty", func(t *testing.T) {
		b, err := json.Marshal(FirewallPolicyDestination{ZoneID: "zone1", MatchingTarget: "ANY"})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if strings.Contains(string(b), "web_group_id") {
			t.Errorf("web_group_id must be omitted when empty: %s", b)
		}
	})

	t.Run("survives a read-modify-write", func(t *testing.T) {
		in := `{"zone_id":"zone1","matching_target":"WEB","matching_target_type":"OBJECT","web_group_id":"` + id + `","web_domains":[]}`
		var dst FirewallPolicyDestination
		if err := json.Unmarshal([]byte(in), &dst); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if dst.WebGroupID != id {
			t.Fatalf("web_group_id = %q, want %q", dst.WebGroupID, id)
		}
		out, err := json.Marshal(dst)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if !strings.Contains(string(out), id) {
			t.Errorf("web_group_id lost on re-marshal: %s", out)
		}
	})
}
