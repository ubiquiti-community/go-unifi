package unifi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDeviceGuardSetting(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if handleNewStyleSetup(w, r) {
			return
		}
		if r.URL.Path != "/proxy/network/v2/api/site/lab/device-guard/setting" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			_, _ = w.Write([]byte(`{"enabled":true,"network_mode":"custom","network_ids":["a"],"response":"alert",
 "auto_release_hours":24,"learning_enabled":false,"decoys":[{"network_id":"a","ip_address":"192.0.2.10","version":"v4","state":"active"}]}`))
		case http.MethodPut:
			var body map[string]json.RawMessage
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			for key, want := range map[string]string{"auto_release_hours": "null", "network_ids": "[]", "excluded_macs": "[]", "enabled": "false", "response": `"alert"`, "network_mode": `"all"`, "keep_internet_access": "false"} {
				if string(body[key]) != want {
					t.Errorf("%s: got %s, want %s", key, body[key], want)
				}
			}
			if len(body) != 7 {
				t.Errorf("unexpected fields: %v", body)
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
	}))
	defer srv.Close()
	ctx := t.Context()
	c, err := New(ctx, &Config{BaseURL: srv.URL, APIKey: "test-key"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.GetDeviceGuardSetting(ctx, "lab")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Enabled || got.AutoReleaseHours == nil || *got.AutoReleaseHours != 24 || len(got.Decoys) != 1 || got.Decoys[0].IPAddress != "192.0.2.10" {
		t.Fatalf("unexpected settings: %+v", got)
	}
	if err := c.UpdateDeviceGuardSetting(ctx, "lab", DeviceGuardConfig{NetworkMode: "all", Response: "alert"}); err != nil {
		t.Fatal(err)
	}
}
