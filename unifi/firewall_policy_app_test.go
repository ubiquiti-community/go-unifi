package unifi

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// TestFirewallPolicyDestinationAppTargets covers the app_ids and
// app_category_ids of a firewall policy destination with matching_target APP
// or APP_CATEGORY (terraform-provider-unifi #714). The controller shape used
// here is the one reported in that issue: a JSON array of numbers.
func TestFirewallPolicyDestinationAppTargets(t *testing.T) {
	t.Run("marshal", func(t *testing.T) {
		b, err := json.Marshal(FirewallPolicyDestination{
			ZoneID:         "zone1",
			MatchingTarget: "APP",
			AppIDs:         []int64{1310919},
		})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		s := string(b)
		for _, want := range []string{`"matching_target":"APP"`, `"app_ids":[1310919]`} {
			if !strings.Contains(s, want) {
				t.Errorf("expected %s in %s", want, s)
			}
		}
		if strings.Contains(s, "app_category_ids") {
			t.Errorf("app_category_ids must be omitted when empty: %s", s)
		}
	})

	t.Run("marshal category", func(t *testing.T) {
		b, err := json.Marshal(FirewallPolicyDestination{
			MatchingTarget: "APP_CATEGORY",
			AppCategoryIDs: []int64{4, 18},
		})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if !strings.Contains(string(b), `"app_category_ids":[4,18]`) {
			t.Errorf("unexpected payload %s", b)
		}
	})

	t.Run("omitted when empty", func(t *testing.T) {
		b, err := json.Marshal(FirewallPolicyDestination{ZoneID: "zone1", MatchingTarget: "ANY"})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if strings.Contains(string(b), "app_") {
			t.Errorf("app fields must be omitted when empty: %s", b)
		}
	})

	t.Run("unmarshal", func(t *testing.T) {
		var dst FirewallPolicyDestination
		in := `{"zone_id":"zone1","matching_target":"APP","app_ids":[1310919],"app_category_ids":[7],"match_opposite_ports":false,"port_matching_type":"ANY"}`
		if err := json.Unmarshal([]byte(in), &dst); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if !reflect.DeepEqual(dst.AppIDs, []int64{1310919}) || !reflect.DeepEqual(dst.AppCategoryIDs, []int64{7}) {
			t.Errorf("got app_ids=%v app_category_ids=%v", dst.AppIDs, dst.AppCategoryIDs)
		}
	})
}
