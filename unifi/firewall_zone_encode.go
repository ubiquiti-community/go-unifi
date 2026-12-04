package unifi

import "encoding/json"

// MarshalJSON leaves out ExternalID, the zone's Integration API UUID (the id
// that GetFirewallPolicyOrdering takes). The controller assigns it, and the v2
// zone endpoint has rejected another server-computed field on write
// (default_zone, terraform-provider-unifi#310), so it is never sent.
func (z FirewallZone) MarshalJSON() ([]byte, error) {
	type alias FirewallZone
	a := alias(z)
	a.ExternalID = ""
	return json.Marshal(a)
}
