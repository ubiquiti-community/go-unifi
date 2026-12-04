package settings

import (
	"encoding/json"
	"testing"
)

// TestGuestAccessExpire checks expire decodes whether the controller sends a
// number of minutes (UniFi Network 10.6.109), a numeric string or "custom",
// and is sent back as a number, or as "custom".
func TestGuestAccessExpire(t *testing.T) {
	cases := []struct {
		name       string
		expire     string
		wantExpire string
		wantWire   string
	}{
		{"number", `480`, "480", `480`},
		{"numeric string", `"480"`, "480", `480`},
		{"custom", `"custom"`, "custom", `"custom"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := `{"key":"guest_access","auth":"hotspot","expire":` + tc.expire +
				`,"expire_number":8,"expire_unit":60,"portal_enabled":true}`

			var s GuestAccess
			if err := json.Unmarshal([]byte(raw), &s); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if s.GetKey() != "guest_access" {
				t.Errorf("GetKey() = %q, want guest_access", s.GetKey())
			}
			if string(s.Expire) != tc.wantExpire {
				t.Errorf("Expire = %q, want %q", s.Expire, tc.wantExpire)
			}
			if s.ExpireNumber == nil || *s.ExpireNumber != 8 || s.ExpireUnit == nil || *s.ExpireUnit != 60 {
				t.Errorf("ExpireNumber = %v, ExpireUnit = %v, want 8, 60", s.ExpireNumber, s.ExpireUnit)
			}
			if s.Auth != "hotspot" || !s.PortalEnabled {
				t.Errorf("Auth = %q, PortalEnabled = %v, want hotspot, true", s.Auth, s.PortalEnabled)
			}

			b, err := json.Marshal(&s)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var m map[string]json.RawMessage
			if err := json.Unmarshal(b, &m); err != nil {
				t.Fatalf("unmarshal marshalled setting: %v", err)
			}
			if string(m["expire"]) != tc.wantWire {
				t.Errorf("marshalled expire = %s, want %s", m["expire"], tc.wantWire)
			}
		})
	}
}
