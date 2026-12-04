package unifi

import (
	"encoding/json"
	"strings"
	"testing"
)

// Regression for terraform-provider-unifi zone CREATE 500: an empty NetworkIDs
// must serialize as "network_ids":[] (the controller 500s when the field is
// omitted). Before dropping omitempty this body had no network_ids key.
func TestFirewallZoneMarshalIncludesEmptyNetworkIDs(t *testing.T) {
	b, err := json.Marshal(&FirewallZone{Name: "tf-canary", NetworkIDs: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	if !strings.Contains(got, `"network_ids":[]`) {
		t.Fatalf("expected network_ids to be present as []; got %s", got)
	}
	if strings.Contains(got, "default_zone") {
		t.Fatalf("default_zone should be omitted on write; got %s", got)
	}
}

// external_id is the zone's Integration API UUID: decoded on read, never sent.
func TestFirewallZoneExternalIDIsReadOnly(t *testing.T) {
	const externalID = "aaaaaaaa-0000-0000-0000-000000000001"
	var z FirewallZone
	err := json.Unmarshal([]byte(`{"_id":"zone-1","name":"Internal","zone_key":"internal",`+
		`"external_id":"`+externalID+`","network_ids":[]}`), &z)
	if err != nil {
		t.Fatal(err)
	}
	if z.ExternalID != externalID {
		t.Fatalf("ExternalID = %q, want %q", z.ExternalID, externalID)
	}

	for _, v := range []any{z, &z} {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		got := string(b)
		if strings.Contains(got, "external_id") {
			t.Fatalf("external_id should be omitted on write; got %s", got)
		}
		if !strings.Contains(got, `"_id":"zone-1"`) || !strings.Contains(got, `"name":"Internal"`) {
			t.Fatalf("other fields must still be sent; got %s", got)
		}
	}
	if z.ExternalID != externalID {
		t.Fatal("marshalling cleared the caller's ExternalID")
	}
}
