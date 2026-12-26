package unifi

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestFirewallPolicySourceMACBinding guards terraform-provider-unifi #575: the
// controller only keeps match_mac on a source with matching_target IP when the
// bound MAC is sent as `mac`; without it the API answers
// api.err.MissingFirewallPolicySourceIpMac.
func TestFirewallPolicySourceMACBinding(t *testing.T) {
	t.Run("marshal", func(t *testing.T) {
		b, err := json.Marshal(FirewallPolicySource{
			ZoneID:         "zone1",
			MatchingTarget: "IP",
			IPs:            []string{"192.168.1.10"},
			MatchMAC:       true,
			MAC:            "aa:bb:cc:dd:ee:ff",
		})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		s := string(b)
		for _, want := range []string{`"match_mac":true`, `"mac":"aa:bb:cc:dd:ee:ff"`} {
			if !strings.Contains(s, want) {
				t.Errorf("expected %s in %s", want, s)
			}
		}
	})

	t.Run("omitted when empty", func(t *testing.T) {
		b, err := json.Marshal(FirewallPolicySource{ZoneID: "zone1", MatchingTarget: "IP"})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if strings.Contains(string(b), `"mac"`) {
			t.Errorf("mac must be omitted when empty: %s", b)
		}
	})

	t.Run("unmarshal", func(t *testing.T) {
		var src FirewallPolicySource
		in := `{"zone_id":"zone1","matching_target":"IP","ips":["192.168.1.10"],"match_mac":true,"mac":"aa:bb:cc:dd:ee:ff"}`
		if err := json.Unmarshal([]byte(in), &src); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if !src.MatchMAC || src.MAC != "aa:bb:cc:dd:ee:ff" {
			t.Errorf("got match_mac=%v mac=%q", src.MatchMAC, src.MAC)
		}
	})
}

// TestFirewallPolicySourceMACs guards the MAC list of a source with
// matching_target MAC. It is a different field from client_macs (CLIENT) and
// from mac (the IP/MAC binding). Without it the list is lost on a
// read-modify-write, and the controller refuses the update with
// api.err.EmptyFirewallPolicySourceMacs.
func TestFirewallPolicySourceMACs(t *testing.T) {
	t.Run("survives a read-modify-write", func(t *testing.T) {
		in := `{"zone_id":"zone1","matching_target":"MAC","matching_target_type":"SPECIFIC",` +
			`"macs":["aa:bb:cc:dd:ee:02","aa:bb:cc:dd:ee:01"]}`
		var src FirewallPolicySource
		if err := json.Unmarshal([]byte(in), &src); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if len(src.MACs) != 2 || len(src.ClientMACs) != 0 || src.MAC != "" {
			t.Fatalf("got macs=%v client_macs=%v mac=%q", src.MACs, src.ClientMACs, src.MAC)
		}
		out, err := json.Marshal(src)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if want := `"macs":["aa:bb:cc:dd:ee:02","aa:bb:cc:dd:ee:01"]`; !strings.Contains(string(out), want) {
			t.Errorf("expected %s in %s", want, out)
		}
	})

	t.Run("omitted when empty", func(t *testing.T) {
		b, err := json.Marshal(FirewallPolicySource{ZoneID: "zone1", MatchingTarget: "ANY"})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if strings.Contains(string(b), `"macs"`) {
			t.Errorf("macs must be omitted when empty: %s", b)
		}
	})
}
