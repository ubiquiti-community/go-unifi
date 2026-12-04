package unifi

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
)

// IntegrationFirewallPolicy is a firewall policy as listed by the UniFi Network
// Integration API (GET /integration/v1/sites/{siteId}/firewall/policies). Only
// the fields needed to match it to a v2 FirewallPolicy are decoded.
//
// ID and the zone ids are Integration API UUIDs, the ids that
// GetFirewallPolicyOrdering takes; a v2 firewall zone's external_id is its
// Integration API id. The v2 policy carries no Integration API id, but Index is per zone
// pair and equal to the v2 policy's index, so (source zone, destination zone,
// index) identifies the same policy in both APIs.
//
// Network 10.6.109 has been seen returning a null id for policies created
// before the site migrated to the zone-based firewall; such an ID decodes as "",
// as it does in FirewallPolicyOrdering.
type IntegrationFirewallPolicy struct {
	ID          string                            `json:"id"`
	Index       int64                             `json:"index"`
	Name        string                            `json:"name"`
	Source      IntegrationFirewallPolicyZone     `json:"source"`
	Destination IntegrationFirewallPolicyZone     `json:"destination"`
	Metadata    IntegrationFirewallPolicyMetadata `json:"metadata"`
}

// IntegrationFirewallPolicyZone is the source or destination of an
// IntegrationFirewallPolicy.
type IntegrationFirewallPolicyZone struct {
	ZoneID string `json:"zoneId"`
}

// IntegrationFirewallPolicyMetadata tells user-defined policies from the rest.
type IntegrationFirewallPolicyMetadata struct {
	Origin string `json:"origin"` // USER_DEFINED|SYSTEM_DEFINED|DERIVED
}

// ListIntegrationFirewallPolicies returns every firewall policy of the site
// known to the Integration API, following offset/limit pagination.
func (c *ApiClient) ListIntegrationFirewallPolicies(
	ctx context.Context,
	siteID IntegrationSiteID,
) ([]IntegrationFirewallPolicy, error) {
	var policies []IntegrationFirewallPolicy
	for offset := 0; ; {
		var page integrationPage[IntegrationFirewallPolicy]
		err := c.do(
			ctx,
			http.MethodGet,
			fmt.Sprintf("integration/v1/sites/%s/firewall/policies", siteID),
			nil,
			&page,
			map[string]string{
				"offset": strconv.Itoa(offset),
				"limit":  strconv.Itoa(integrationPageLimit),
			},
		)
		if err != nil {
			return nil, err
		}

		policies = append(policies, page.Data...)
		offset += len(page.Data)
		if len(page.Data) == 0 || offset >= page.TotalCount {
			return policies, nil
		}
	}
}
