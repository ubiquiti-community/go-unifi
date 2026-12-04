package unifi

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// integrationFirewallPoliciesTestServer fakes an API-key UniFi OS controller
// serving the Integration API site listing and the firewall policy listing of
// the site twoSitesBody calls "default", two policies per page. It records the
// offset/limit of each policy listing request.
func integrationFirewallPoliciesTestServer(
	t *testing.T,
	policies []string,
) (*httptest.Server, func() []string) {
	t.Helper()
	var (
		mu    sync.Mutex
		pages []string
	)
	path := integrationSitesPath + "/" + orderingSiteID + "/firewall/policies"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if handleNewStyleSetup(w, r) {
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && r.URL.Path == integrationSitesPath {
			_, _ = w.Write([]byte(twoSitesBody))
			return
		}
		if r.Method != http.MethodGet || r.URL.Path != path || r.Header.Get("X-Api-Key") != "test-key" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"statusCode":400,"statusName":"BAD_REQUEST",` +
				`"code":"api.request.argument-type-mismatch","message":"bad site id"}`))
			return
		}

		var offset int
		_, _ = fmt.Sscanf(r.URL.Query().Get("offset"), "%d", &offset)
		mu.Lock()
		pages = append(pages, r.URL.Query().Get("offset")+"/"+r.URL.Query().Get("limit"))
		mu.Unlock()

		end := min(offset+2, len(policies))
		page := policies[offset:end]
		_, _ = fmt.Fprintf(
			w,
			`{"offset":%d,"limit":2,"count":%d,"totalCount":%d,"data":[%s]}`,
			offset, len(page), len(policies), strings.Join(page, ","),
		)
	}))
	t.Cleanup(srv.Close)
	return srv, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), pages...)
	}
}

func TestListIntegrationFirewallPolicies_FollowsPaginationAndDecodes(t *testing.T) {
	policies := []string{
		`{"id":"` + orderingPolA + `","index":10000,"name":"Allow A","enabled":true,
		  "source":{"zoneId":"` + orderingSrc + `","trafficFilter":{"type":"PORT"}},
		  "destination":{"zoneId":"` + orderingDst + `"},
		  "metadata":{"origin":"USER_DEFINED"}}`,
		// Created before the zone-based firewall migration: the id is null.
		`{"id":null,"index":10001,"name":"Legacy",
		  "source":{"zoneId":"` + orderingSrc + `"},"destination":{"zoneId":"` + orderingDst + `"},
		  "metadata":{"origin":"USER_DEFINED"}}`,
		`{"id":"` + orderingPolC + `","index":30000,"name":"Block invalid",
		  "source":{"zoneId":"` + orderingSrc + `"},"destination":{"zoneId":"` + orderingDst + `"},
		  "metadata":{"origin":"SYSTEM_DEFINED"}}`,
	}
	srv, pages := integrationFirewallPoliciesTestServer(t, policies)
	c := newOrderingTestClient(t, srv)
	ctx := context.Background()

	siteID, err := c.ResolveIntegrationSiteID(ctx, "default")
	if err != nil {
		t.Fatalf("ResolveIntegrationSiteID errored: %v", err)
	}
	got, err := c.ListIntegrationFirewallPolicies(ctx, siteID)
	if err != nil {
		t.Fatalf("ListIntegrationFirewallPolicies errored: %v", err)
	}

	policy := func(id string, index int64, name, origin string) IntegrationFirewallPolicy {
		return IntegrationFirewallPolicy{
			ID:          id,
			Index:       index,
			Name:        name,
			Source:      IntegrationFirewallPolicyZone{ZoneID: orderingSrc},
			Destination: IntegrationFirewallPolicyZone{ZoneID: orderingDst},
			Metadata:    IntegrationFirewallPolicyMetadata{Origin: origin},
		}
	}
	want := []IntegrationFirewallPolicy{
		policy(orderingPolA, 10000, "Allow A", "USER_DEFINED"),
		policy("", 10001, "Legacy", "USER_DEFINED"),
		policy(orderingPolC, 30000, "Block invalid", "SYSTEM_DEFINED"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}

	if p := pages(); !reflect.DeepEqual(p, []string{"0/200", "2/200"}) {
		t.Errorf("offset/limit requested = %v, want [0/200 2/200]", p)
	}
}

func TestListIntegrationFirewallPolicies_SurfacesControllerError(t *testing.T) {
	srv, pages := integrationFirewallPoliciesTestServer(t, nil)
	c := newOrderingTestClient(t, srv)

	_, err := c.ListIntegrationFirewallPolicies(context.Background(), "not-a-site-uuid")
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "api.request.argument-type-mismatch: bad site id") {
		t.Errorf("error %q does not carry the controller message", err)
	}
	if len(pages()) != 0 {
		t.Errorf("pages = %v, want none served", pages())
	}
}
