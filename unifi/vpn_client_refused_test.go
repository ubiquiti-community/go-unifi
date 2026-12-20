package unifi

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A refused WireGuard-client update must not carry the client's secrets in its
// error: the error string ends up in Terraform's diagnostics, so in CI logs and
// in a reconciler's status. The controller refuses with an api.err code; the
// error keeps the code and the (redacted) payload, never the private key or
// the pre-shared key.
func TestUpdateVPNClientRefusedRedactsSecrets(t *testing.T) {
	const (
		site      = "default"
		id        = "0123456789abcdef01234567"
		planted   = "PLANTED+PRIVATE+KEY+aaaaaaaaaaaaaaaaaaaaaaaa="
		plantedPS = "PLANTED+PRESHARED+KEY+bbbbbbbbbbbbbbbbbbbbbbb="
		subnet6   = "2001:db8:250::10/128"
	)
	putPath := "/proxy/network/api/s/" + site + "/rest/networkconf/" + id
	var sent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if handleNewStyleSetup(w, r) {
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == loginPathNew {
			w.Header().Set("X-Csrf-Token", "tok")
			w.WriteHeader(http.StatusOK)
			return
		}
		if r.Method == http.MethodPut && r.URL.Path == putPath {
			b, _ := io.ReadAll(r.Body)
			sent = string(b)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"meta":{"rc":"error","msg":"api.err.NotDeployableIPv6Subnet"},"data":[]}`))
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	c, err := New(context.Background(), &Config{BaseURL: srv.URL, Username: "admin", Password: "admin"})
	if err != nil {
		t.Fatalf("client init: %v", err)
	}

	name, subnet, vpnType, mode := "wg-client", "192.0.2.10/32", "wireguard-client", "manual"
	key, psk, ipv6 := planted, plantedPS, subnet6
	_, err = c.UpdateNetwork(context.Background(), site, &Network{
		ID:                                 id,
		Name:                               &name,
		Purpose:                            PurposeVPNClient,
		IPSubnet:                           &subnet,
		IPV6Subnet:                         &ipv6,
		VPNType:                            &vpnType,
		WireguardClientMode:                &mode,
		WireguardPrivateKey:                &key,
		WireguardClientPresharedKeyEnabled: true,
		WireguardClientPresharedKey:        &psk,
	})
	if err == nil {
		t.Fatal("UpdateNetwork: want the controller's refusal, got nil")
	}
	// The request really carried the secrets (and the v6 subnet) to the controller...
	for _, want := range []string{planted, plantedPS, subnet6} {
		if !strings.Contains(sent, want) {
			t.Fatalf("request body lacks %q: the test no longer exercises the path", want)
		}
	}
	// ...and the error names the refusal, keeps the redacted payload, and drops both secrets.
	msg := err.Error()
	if !strings.Contains(msg, "api.err.NotDeployableIPv6Subnet") {
		t.Errorf("error lacks the controller's code: %q", msg)
	}
	if !strings.Contains(msg, "REDACTED") {
		t.Errorf("error lacks the redaction marker: %q", msg)
	}
	for _, secret := range []string{planted, plantedPS} {
		if strings.Contains(msg, secret) {
			t.Errorf("error carries a secret value (%d bytes)", len(secret))
		}
	}
}
