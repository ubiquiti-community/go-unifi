// Code generated from ace.jar fields *.json files
// DO NOT EDIT.

package unifi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/ubiquiti-community/go-unifi/unifi/types"
)

// just to fix compile issues with the import.
var (
	_ context.Context
	_ fmt.Formatter
	_ json.Marshaler
	_ types.Number
	_ strconv.NumError
	_ strings.Builder
)

type Network struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	AuthKey                                       *string                         `json:"x_auth_key,omitempty"`
	AutoScaleEnabled                              *bool                           `json:"auto_scale_enabled,omitempty"`
	CaCrt                                         *string                         `json:"x_ca_crt,omitempty"`
	CaKey                                         *string                         `json:"x_ca_key,omitempty"`
	DHCPDBootEnabled                              bool                            `json:"dhcpd_boot_enabled"`
	DHCPDBootFilename                             *string                         `json:"dhcpd_boot_filename,omitempty"` // .{1,256}
	DHCPDBootServer                               string                          `json:"dhcpd_boot_server"`             // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$|(?=^.{3,253}$)(^((?!-)[a-zA-Z0-9-]{1,63}(?<!-)\.)+[a-zA-Z]{2,63}$)|[a-zA-Z0-9-]{1,63}|^$
	DHCPDConflictChecking                         bool                            `json:"dhcpd_conflict_checking"`
	DHCPDDNS1                                     *string                         `json:"dhcpd_dns_1,omitempty"`
	DHCPDDNS2                                     *string                         `json:"dhcpd_dns_2,omitempty"`
	DHCPDDNS3                                     *string                         `json:"dhcpd_dns_3,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDDNS4                                     *string                         `json:"dhcpd_dns_4,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDDNSEnabled                               bool                            `json:"dhcpd_dns_enabled"`
	DHCPDEnabled                                  bool                            `json:"dhcpd_enabled"`
	DHCPDGateway                                  *string                         `json:"dhcpd_gateway,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDGatewayEnabled                           bool                            `json:"dhcpd_gateway_enabled"`
	DHCPDIP1                                      string                          `json:"dhcpd_ip_1"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDIP2                                      string                          `json:"dhcpd_ip_2"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDIP3                                      string                          `json:"dhcpd_ip_3"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDLeaseTime                                *int64                          `json:"dhcpd_leasetime,omitempty"`
	DHCPDMAC1                                     string                          `json:"dhcpd_mac_1"`           // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	DHCPDMAC2                                     string                          `json:"dhcpd_mac_2"`           // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	DHCPDMAC3                                     string                          `json:"dhcpd_mac_3"`           // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	DHCPDNtp1                                     *string                         `json:"dhcpd_ntp_1,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDNtp2                                     *string                         `json:"dhcpd_ntp_2,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDNtpEnabled                               bool                            `json:"dhcpd_ntp_enabled"`
	DHCPDStart                                    *string                         `json:"dhcpd_start,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDStop                                     *string                         `json:"dhcpd_stop,omitempty"`  // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDTFTPServer                               *string                         `json:"dhcpd_tftp_server,omitempty"`
	DHCPDTimeOffset                               *int64                          `json:"dhcpd_time_offset,omitempty"` // ^0$|^-?([1-9]([0-9]{1,3})?|[1-7][0-9]{4}|[8][0-5][0-9]{3}|86[0-3][0-9]{2}|86400)$
	DHCPDTimeOffsetEnabled                        bool                            `json:"dhcpd_time_offset_enabled"`
	DHCPDUnifiController                          *string                         `json:"dhcpd_unifi_controller,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDV6AllowSlaac                             bool                            `json:"dhcpdv6_allow_slaac"`
	DHCPDV6DNS1                                   *string                         `json:"dhcpdv6_dns_1,omitempty"`
	DHCPDV6DNS2                                   *string                         `json:"dhcpdv6_dns_2,omitempty"`
	DHCPDV6DNS3                                   *string                         `json:"dhcpdv6_dns_3,omitempty"`
	DHCPDV6DNS4                                   *string                         `json:"dhcpdv6_dns_4,omitempty"`
	DHCPDV6DNSAuto                                bool                            `json:"dhcpdv6_dns_auto"`
	DHCPDV6Enabled                                bool                            `json:"dhcpdv6_enabled"`
	DHCPDV6LeaseTime                              *int64                          `json:"dhcpdv6_leasetime,omitempty"`
	DHCPDV6Start                                  *string                         `json:"dhcpdv6_start,omitempty"`
	DHCPDV6Stop                                   *string                         `json:"dhcpdv6_stop,omitempty"`
	DHCPDWPAdUrl                                  *string                         `json:"dhcpd_wpad_url,omitempty"`
	DHCPDWins1                                    *string                         `json:"dhcpd_wins_1,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDWins2                                    *string                         `json:"dhcpd_wins_2,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPDWinsEnabled                              bool                            `json:"dhcpd_wins_enabled"`
	DHCPRelayEnabled                              bool                            `json:"dhcp_relay_enabled"`
	DHCPRelayServers                              []string                        `json:"dhcp_relay_servers,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	DHCPguardEnabled                              bool                            `json:"dhcpguard_enabled"`
	DPIEnabled                                    bool                            `json:"dpi_enabled"`
	DPIgroupID                                    string                          `json:"dpigroup_id"` // [\d\w-]+|^$
	DhKey                                         *string                         `json:"x_dh_key,omitempty"`
	DomainName                                    *string                         `json:"domain_name,omitempty"` // (?=^.{3,253}$)(^((?!-)[a-zA-Z0-9-]{1,63}(?<!-)\.)+[a-zA-Z]{2,63}$)|^$|[a-zA-Z0-9-]{1,63}
	Enabled                                       *bool                           `json:"enabled,omitempty"`
	ExposedToSiteVPN                              bool                            `json:"exposed_to_site_vpn"`
	FirewallZoneID                                *string                         `json:"firewall_zone_id,omitempty"`
	GatewayDevice                                 string                          `json:"gateway_device"`         // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	GatewayType                                   *string                         `json:"gateway_type,omitempty"` // default|switch
	IGMPFastleave                                 bool                            `json:"igmp_fastleave"`
	IGMPFloodUnknownMulticast                     bool                            `json:"igmp_flood_unknown_multicast"`
	IGMPGroupmembership                           *int64                          `json:"igmp_groupmembership,omitempty"` // [2-9]|[1-9][0-9]{1,2}|[1-2][0-9]{3}|3[0-5][0-9]{2}|3600|^$
	IGMPMaxresponse                               *int64                          `json:"igmp_maxresponse,omitempty"`     // [1-9]|1[0-9]|2[0-5]|^$
	IGMPMcrtrexpiretime                           *int64                          `json:"igmp_mcrtrexpiretime,omitempty"` // [0-9]|[1-9][0-9]{1,2}|[1-2][0-9]{3}|3[0-5][0-9]{2}|3600|^$
	IGMPProxyDownstreamNetworkIDs                 []string                        `json:"igmp_proxy_downstream_networkconf_ids,omitempty"`
	IGMPProxyFor                                  *string                         `json:"igmp_proxy_for,omitempty"` // all|some|none
	IGMPProxyUpstream                             bool                            `json:"igmp_proxy_upstream"`
	IGMPQuerierSwitches                           []NetworkIGMPQuerierSwitches    `json:"igmp_querier_switches,omitempty"`
	IGMPSnooping                                  bool                            `json:"igmp_snooping"`
	IGMPSuppression                               bool                            `json:"igmp_supression"`
	IPAliases                                     []string                        `json:"ip_aliases,omitempty"`     // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([8-9]|[1-2][0-9]|3[0-2])$|^$
	IPSecDhGroup                                  *int64                          `json:"ipsec_dh_group,omitempty"` // 2|5|14|15|16|19|20|21|25|26
	IPSecDynamicRouting                           bool                            `json:"ipsec_dynamic_routing"`
	IPSecEncryption                               *string                         `json:"ipsec_encryption,omitempty"`     // aes128|aes192|aes256|3des
	IPSecEspDhGroup                               *int64                          `json:"ipsec_esp_dh_group,omitempty"`   // 1|2|5|14|15|16|17|18|19|20|21|22|23|24|25|26|27|28|29|30|31|32
	IPSecEspEncryption                            *string                         `json:"ipsec_esp_encryption,omitempty"` // aes128|aes192|aes256|3des
	IPSecEspHash                                  *string                         `json:"ipsec_esp_hash,omitempty"`       // sha1|md5|sha256|sha384|sha512
	IPSecEspLifetime                              *int64                          `json:"ipsec_esp_lifetime,omitempty"`   // ^(?:3[0-9]|[4-9][0-9]|[1-9][0-9]{2,3}|[1-7][0-9]{4}|8[0-5][0-9]{3}|86[0-3][0-9]{2}|86400)$
	IPSecHash                                     *string                         `json:"ipsec_hash,omitempty"`           // sha1|md5|sha256|sha384|sha512
	IPSecIkeDhGroup                               *int64                          `json:"ipsec_ike_dh_group,omitempty"`   // 1|2|5|14|15|16|17|18|19|20|21|22|23|24|25|26|27|28|29|30|31|32
	IPSecIkeEncryption                            *string                         `json:"ipsec_ike_encryption,omitempty"` // aes128|aes192|aes256|3des
	IPSecIkeHash                                  *string                         `json:"ipsec_ike_hash,omitempty"`       // sha1|md5|sha256|sha384|sha512
	IPSecIkeLifetime                              *int64                          `json:"ipsec_ike_lifetime,omitempty"`   // ^(?:3[0-9]|[4-9][0-9]|[1-9][0-9]{2,3}|[1-7][0-9]{4}|8[0-5][0-9]{3}|86[0-3][0-9]{2}|86400)$
	IPSecInterface                                *string                         `json:"ipsec_interface,omitempty"`      // wan[2-9]?
	IPSecKeyExchange                              *string                         `json:"ipsec_key_exchange,omitempty"`   // ikev1|ikev2
	IPSecLocalIDentifier                          *string                         `json:"ipsec_local_identifier,omitempty"`
	IPSecLocalIDentifierEnabled                   bool                            `json:"ipsec_local_identifier_enabled"`
	IPSecLocalIP                                  *string                         `json:"ipsec_local_ip,omitempty"` // ^any$|^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	IPSecPeerIP                                   *string                         `json:"ipsec_peer_ip,omitempty"`
	IPSecPfs                                      bool                            `json:"ipsec_pfs"`
	IPSecPreSharedKey                             *string                         `json:"x_ipsec_pre_shared_key,omitempty"` // [^\"\' ]+
	IPSecProfile                                  *string                         `json:"ipsec_profile,omitempty"`          // customized|azure_dynamic|azure_static
	IPSecRemoteIDentifier                         *string                         `json:"ipsec_remote_identifier,omitempty"`
	IPSecRemoteIDentifierEnabled                  bool                            `json:"ipsec_remote_identifier_enabled"`
	IPSecSeparateIkev2Networks                    bool                            `json:"ipsec_separate_ikev2_networks"`
	IPSecTunnelIP                                 *string                         `json:"ipsec_tunnel_ip,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$
	IPSecTunnelIPEnabled                          bool                            `json:"ipsec_tunnel_ip_enabled"`
	IPSubnet                                      *string                         `json:"ip_subnet,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$
	IPV6Aliases                                   []string                        `json:"ipv6_aliases,omitempty"`
	IPV6ClientAddressAssignment                   *string                         `json:"ipv6_client_address_assignment,omitempty"` // slaac|dhcpv6
	IPV6InterfaceType                             *string                         `json:"ipv6_interface_type,omitempty"`            // static|pd|single_network|none
	IPV6PDAutoPrefixidEnabled                     bool                            `json:"ipv6_pd_auto_prefixid_enabled"`
	IPV6PDInterface                               *string                         `json:"ipv6_pd_interface,omitempty"` // wan[2-9]?
	IPV6PDPrefixid                                string                          `json:"ipv6_pd_prefixid"`            // ^$|[a-fA-F0-9]{1,4}
	IPV6PDStart                                   *string                         `json:"ipv6_pd_start,omitempty"`
	IPV6PDStop                                    *string                         `json:"ipv6_pd_stop,omitempty"`
	IPV6RaEnabled                                 bool                            `json:"ipv6_ra_enabled"`
	IPV6RaPreferredLifetime                       *int64                          `json:"ipv6_ra_preferred_lifetime,omitempty"` // ^([0-9]|[1-8][0-9]|9[0-9]|[1-8][0-9]{2}|9[0-8][0-9]|99[0-9]|[1-8][0-9]{3}|9[0-8][0-9]{2}|99[0-8][0-9]|999[0-9]|[1-8][0-9]{4}|9[0-8][0-9]{3}|99[0-8][0-9]{2}|999[0-8][0-9]|9999[0-9]|[1-8][0-9]{5}|9[0-8][0-9]{4}|99[0-8][0-9]{3}|999[0-8][0-9]{2}|9999[0-8][0-9]|99999[0-9]|[1-8][0-9]{6}|9[0-8][0-9]{5}|99[0-8][0-9]{4}|999[0-8][0-9]{3}|9999[0-8][0-9]{2}|99999[0-8][0-9]|999999[0-9]|[12][0-9]{7}|30[0-9]{6}|31[0-4][0-9]{5}|315[0-2][0-9]{4}|3153[0-5][0-9]{3}|31536000)$|^$
	IPV6RaPriority                                *string                         `json:"ipv6_ra_priority,omitempty"`           // high|medium|low
	IPV6RaValidLifetime                           *int64                          `json:"ipv6_ra_valid_lifetime,omitempty"`     // ^([0-9]|[1-8][0-9]|9[0-9]|[1-8][0-9]{2}|9[0-8][0-9]|99[0-9]|[1-8][0-9]{3}|9[0-8][0-9]{2}|99[0-8][0-9]|999[0-9]|[1-8][0-9]{4}|9[0-8][0-9]{3}|99[0-8][0-9]{2}|999[0-8][0-9]|9999[0-9]|[1-8][0-9]{5}|9[0-8][0-9]{4}|99[0-8][0-9]{3}|999[0-8][0-9]{2}|9999[0-8][0-9]|99999[0-9]|[1-8][0-9]{6}|9[0-8][0-9]{5}|99[0-8][0-9]{4}|999[0-8][0-9]{3}|9999[0-8][0-9]{2}|99999[0-8][0-9]|999999[0-9]|[12][0-9]{7}|30[0-9]{6}|31[0-4][0-9]{5}|315[0-2][0-9]{4}|3153[0-5][0-9]{3}|31536000)$|^$
	IPV6SettingPreference                         *string                         `json:"ipv6_setting_preference,omitempty"`    // auto|manual
	IPV6SingleNetworkInterface                    *string                         `json:"ipv6_single_network_interface,omitempty"`
	IPV6Subnet                                    *string                         `json:"ipv6_subnet,omitempty"`
	IPV6WANDelegationType                         *string                         `json:"ipv6_wan_delegation_type,omitempty"` // pd|single_network|none
	InterfaceMtu                                  *int64                          `json:"interface_mtu,omitempty"`            // ^(6[89]|[7-9][0-9]|[1-9][0-9]{2,3}|[1-5][0-9]{4}|6[0-4][0-9]{3}|65[0-4][0-9]{2}|655[0-2][0-9]|6553[0-6])$
	InterfaceMtuEnabled                           bool                            `json:"interface_mtu_enabled"`
	InternetAccessEnabled                         bool                            `json:"internet_access_enabled"`
	IsNAT                                         bool                            `json:"is_nat"`
	IsWifiTethering                               bool                            `json:"is_wifi_tethering"`
	L2TpAllowWeakCiphers                          bool                            `json:"l2tp_allow_weak_ciphers"`
	L2TpInterface                                 *string                         `json:"l2tp_interface,omitempty"`            // wan[2-9]?
	L2TpLocalWANIP                                *string                         `json:"l2tp_local_wan_ip,omitempty"`         // ^any$|^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	L3InterfaceType                               *string                         `json:"l3_interface_type,omitempty"`         // vlan|port|lag
	LocalPort                                     *int64                          `json:"local_port,omitempty"`                // ^([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])$
	LocalVPNNetworkIDs                            []string                        `json:"local_vpn_networkconf_ids,omitempty"` // [\d\w-]+|^$
	LocalVPNSubnets                               []string                        `json:"local_vpn_subnets,omitempty"`         // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$|^$
	LocalVPNSubnetsMode                           *string                         `json:"local_vpn_subnets_mode,omitempty"`    // all|selected_networks|custom
	LteLanEnabled                                 *bool                           `json:"lte_lan_enabled,omitempty"`
	MACOverride                                   string                          `json:"mac_override"` // (^$|^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$)
	MACOverrideEnabled                            bool                            `json:"mac_override_enabled"`
	MdnsEnabled                                   bool                            `json:"mdns_enabled"`
	MssClamp                                      *string                         `json:"mss_clamp,omitempty"`          // auto|custom|disabled
	MssClampIPV6                                  *string                         `json:"mss_clamp_ipv6,omitempty"`     // auto|custom|disabled
	MssClampMss                                   *int64                          `json:"mss_clamp_mss,omitempty"`      // ^(50[0-9]|5[1-9][0-9]|[6-9][0-9]{2}|[1-7][0-9]{3}|8[0-8][0-9]{2}|89[0-5][0-9]|8960)$
	MssClampMssIPV6                               *int64                          `json:"mss_clamp_mss_ipv6,omitempty"` // ^(50[0-9]|5[1-9][0-9]|[6-9][0-9]{2}|[1-7][0-9]{3}|8[0-8][0-9]{2}|89[0-5][0-9]|8960)$
	NATOutboundIPAddresses                        []NetworkNATOutboundIPAddresses `json:"nat_outbound_ip_addresses,omitempty"`
	Name                                          *string                         `json:"name,omitempty"`         // .{1,128}
	NetworkGroup                                  *string                         `json:"networkgroup,omitempty"` // LAN[2-8]?
	NetworkIsolationEnabled                       bool                            `json:"network_isolation_enabled"`
	OpenVPNCompressionDisabled                    bool                            `json:"openvpn_compression_disabled"`
	OpenVPNConfiguration                          *string                         `json:"openvpn_configuration,omitempty"`
	OpenVPNConfigurationFilename                  *string                         `json:"openvpn_configuration_filename,omitempty"`
	OpenVPNEncryptionCipher                       *string                         `json:"openvpn_encryption_cipher,omitempty"` // AES_256_CBC|BF_CBC
	OpenVPNInterface                              *string                         `json:"openvpn_interface,omitempty"`         // wan[2-9]?
	OpenVPNLocalAddress                           *string                         `json:"openvpn_local_address,omitempty"`     // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	OpenVPNLocalPort                              *int64                          `json:"openvpn_local_port,omitempty"`        // ^([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])$
	OpenVPNLocalWANIP                             *string                         `json:"openvpn_local_wan_ip,omitempty"`      // ^any$|^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	OpenVPNMode                                   *string                         `json:"openvpn_mode,omitempty"`              // site-to-site|client|server
	OpenVPNPassword                               *string                         `json:"x_openvpn_password,omitempty"`
	OpenVPNRemoteAddress                          *string                         `json:"openvpn_remote_address,omitempty"`      // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	OpenVPNRemoteHost                             *string                         `json:"openvpn_remote_host,omitempty"`         // [^\"\' ]+|^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	OpenVPNRemotePort                             *int64                          `json:"openvpn_remote_port,omitempty"`         // ^([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])$
	OpenVPNSharedSecretKey                        *string                         `json:"x_openvpn_shared_secret_key,omitempty"` // [0-9A-Fa-f]{512}
	OpenVPNUsername                               *string                         `json:"openvpn_username,omitempty"`
	PptpcPassword                                 *string                         `json:"x_pptpc_password,omitempty"` // [^\"\' ]+
	PptpcRequireMppe                              bool                            `json:"pptpc_require_mppe"`
	PptpcRouteDistance                            *int64                          `json:"pptpc_route_distance,omitempty"` // ^[1-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5]$|^$
	PptpcServerIP                                 *string                         `json:"pptpc_server_ip,omitempty"`      // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|(?=^.{3,253}$)(^((?!-)[a-zA-Z0-9-]{1,63}(?<!-)\.)+[a-zA-Z]{2,63}$)|^[a-zA-Z0-9-]{1,63}$
	PptpcUsername                                 *string                         `json:"pptpc_username,omitempty"`       // [^\"\' ]+
	Priority                                      *int64                          `json:"priority,omitempty"`             // [1-4]
	Purpose                                       string                          `json:"purpose"`                        // corporate|guest|remote-user-vpn|site-vpn|vlan-only|vpn-client|wan
	RADIUSProfileID                               *string                         `json:"radiusprofile_id,omitempty"`
	RemoteSiteID                                  *string                         `json:"remote_site_id,omitempty"`
	RemoteSiteSubnets                             []string                        `json:"remote_site_subnets,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|30)$|^$
	RemoteVPNDynamicSubnetsEnabled                bool                            `json:"remote_vpn_dynamic_subnets_enabled"`
	RemoteVPNSubnets                              []string                        `json:"remote_vpn_subnets,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$|^$
	ReportWANEvent                                bool                            `json:"report_wan_event"`
	RequireMschapv2                               bool                            `json:"require_mschapv2"`
	RouteDistance                                 *int64                          `json:"route_distance,omitempty"`  // ^[1-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5]$|^$
	RoutedLagIDX                                  *int64                          `json:"routed_lag_idx,omitempty"`  // ([0-9]|[1-9][0-9])
	RoutedPortIDX                                 *int64                          `json:"routed_port_idx,omitempty"` // ([0-9]|[1-9][0-9])
	SdwanRemoteSiteID                             *string                         `json:"sdwan_remote_site_id,omitempty"`
	SdwanUnderlay                                 bool                            `json:"sdwan_underlay"`
	ServerCrt                                     *string                         `json:"x_server_crt,omitempty"`
	ServerKey                                     *string                         `json:"x_server_key,omitempty"`
	SettingPreference                             *string                         `json:"setting_preference,omitempty"` // auto|manual
	SharedClientCrt                               *string                         `json:"x_shared_client_crt,omitempty"`
	SharedClientKey                               *string                         `json:"x_shared_client_key,omitempty"`
	SingleNetworkLan                              *string                         `json:"single_network_lan,omitempty"`
	UPnPEnabled                                   *bool                           `json:"upnp_enabled,omitempty"`
	UPnPLanEnabled                                bool                            `json:"upnp_lan_enabled"`
	UPnPNatPMPEnabled                             *bool                           `json:"upnp_nat_pmp_enabled,omitempty"`
	UPnPSecureMode                                *bool                           `json:"upnp_secure_mode,omitempty"`
	UPnPWANInterface                              *string                         `json:"upnp_wan_interface,omitempty"`
	UidPolicyEnabled                              bool                            `json:"uid_policy_enabled"`
	UidPolicyName                                 *string                         `json:"uid_policy_name,omitempty"`
	UidPublicGatewayPort                          *int64                          `json:"uid_public_gateway_port,omitempty"` // ^([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])$
	UidTrafficRulesAllowedIPsAndHostnames         []string                        `json:"uid_traffic_rules_allowed_ips_and_hostnames,omitempty"`
	UidTrafficRulesEnabled                        bool                            `json:"uid_traffic_rules_enabled"`
	UidVPNCustomRouting                           []string                        `json:"uid_vpn_custom_routing,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|3[0-2])$
	UidVPNDefaultDNSSuffix                        *string                         `json:"uid_vpn_default_dns_suffix,omitempty"`
	UidVPNMasqueradeEnabled                       bool                            `json:"uid_vpn_masquerade_enabled"`
	UidVPNMaxConnectionTimeSeconds                *int64                          `json:"uid_vpn_max_connection_time_seconds,omitempty"` // ^[1-9][0-9]*$
	UidVPNSyncPublicIP                            bool                            `json:"uid_vpn_sync_public_ip"`
	UidVPNType                                    *string                         `json:"uid_vpn_type,omitempty"` // openvpn|wireguard
	UidWorkspaceUrl                               *string                         `json:"uid_workspace_url,omitempty"`
	UplinkBand                                    *string                         `json:"uplink_band,omitempty"`       // ng|na|6e
	UplinkIDentity                                *string                         `json:"uplink_identity,omitempty"`   // ^.{0,128}$
	UplinkPassword                                *string                         `json:"x_uplink_password,omitempty"` // ^.{0,256}$
	UplinkSSID                                    *string                         `json:"uplink_ssid,omitempty"`       // ^.{0,32}$
	UplinkSecurity                                *string                         `json:"uplink_security,omitempty"`   // Open|WEP|WPA2-Personal|WPA3-Personal|WPA2-Enterprise|WPA3-Enterprise
	UserGroupID                                   *string                         `json:"usergroup_id,omitempty"`
	VLAN                                          *int64                          `json:"vlan,omitempty"` // [2-9]|[1-9][0-9]{1,2}|[1-3][0-9]{3}|400[0-9]|401[0-8]|^$
	VLANEnabled                                   bool                            `json:"vlan_enabled"`
	VPNBindingMode                                *string                         `json:"vpn_binding_mode,omitempty"` // static|interface|any
	VPNClientConfigurationRemoteIPOverride        *string                         `json:"vpn_client_configuration_remote_ip_override,omitempty"`
	VPNClientConfigurationRemoteIPOverrideEnabled *bool                           `json:"vpn_client_configuration_remote_ip_override_enabled,omitempty"`
	VPNClientDefaultRoute                         bool                            `json:"vpn_client_default_route"`
	VPNClientPullDNS                              bool                            `json:"vpn_client_pull_dns"`
	VPNProtocol                                   *string                         `json:"vpn_protocol,omitempty"`       // TCP|UDP
	VPNType                                       *string                         `json:"vpn_type,omitempty"`           // auto|ipsec-vpn|openvpn-client|openvpn-server|openvpn-vpn|pptp-client|l2tp-server|pptp-server|sdwan-hub-spoke-tunnel|sdwan-mesh-tunnel|uid-server|wireguard-server|wireguard-client
	VrrpIPSubnetGw1                               *string                         `json:"vrrp_ip_subnet_gw1,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|30)$
	VrrpIPSubnetGw2                               *string                         `json:"vrrp_ip_subnet_gw2,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([1-9]|[1-2][0-9]|30)$
	VrrpVrid                                      *int64                          `json:"vrrp_vrid,omitempty"`          // [1-9]|[1-9][0-9]
	WANDHCPCos                                    *int64                          `json:"wan_dhcp_cos,omitempty"`       // [0-7]|^$
	WANDHCPOptions                                []NetworkWANDHCPOptions         `json:"wan_dhcp_options,omitempty"`
	WANDHCPv6Cos                                  *int64                          `json:"wan_dhcpv6_cos,omitempty"` // [0-7]|^$
	WANDHCPv6Options                              []NetworkWANDHCPv6Options       `json:"wan_dhcpv6_options,omitempty"`
	WANDHCPv6PDSize                               *int64                          `json:"wan_dhcpv6_pd_size,omitempty"` // ^(4[89]|5[0-9]|6[0-4])$|^$
	WANDHCPv6PDSizeAuto                           bool                            `json:"wan_dhcpv6_pd_size_auto"`
	WANDNS1                                       *string                         `json:"wan_dns1,omitempty"`           // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	WANDNS2                                       *string                         `json:"wan_dns2,omitempty"`           // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	WANDNS3                                       string                          `json:"wan_dns3"`                     // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	WANDNS4                                       string                          `json:"wan_dns4"`                     // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	WANDNSPreference                              *string                         `json:"wan_dns_preference,omitempty"` // auto|manual
	WANDsliteRemoteHost                           *string                         `json:"wan_dslite_remote_host,omitempty"`
	WANDsliteRemoteHostAuto                       bool                            `json:"wan_dslite_remote_host_auto"`
	WANEgressQOS                                  *int64                          `json:"wan_egress_qos,omitempty"` // [1-7]|^$
	WANEgressQOSEnabled                           *bool                           `json:"wan_egress_qos_enabled,omitempty"`
	WANFailoverPriority                           *int64                          `json:"wan_failover_priority,omitempty"`   // [1-9]
	WANGateway                                    *string                         `json:"wan_gateway,omitempty"`             // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	WANGatewayV6                                  string                          `json:"wan_gateway_v6"`                    // ^(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$|^$
	WANIP                                         *string                         `json:"wan_ip,omitempty"`                  // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	WANIPAliases                                  []string                        `json:"wan_ip_aliases,omitempty"`          // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([8-9]|[1-2][0-9]|3[0-2])$|^$
	WANIPV6                                       string                          `json:"wan_ipv6"`                          // ^(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$|^$
	WANIPV6DNS1                                   *string                         `json:"wan_ipv6_dns1,omitempty"`           // ^(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$|^$
	WANIPV6DNS2                                   *string                         `json:"wan_ipv6_dns2,omitempty"`           // ^(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$|^$
	WANIPV6DNSPreference                          *string                         `json:"wan_ipv6_dns_preference,omitempty"` // auto|manual
	WANLoadBalanceType                            *string                         `json:"wan_load_balance_type,omitempty"`   // failover-only|weighted
	WANLoadBalanceWeight                          *int64                          `json:"wan_load_balance_weight,omitempty"` // ^$|[1-9]|[1-9][0-9]
	WANNetmask                                    *string                         `json:"wan_netmask,omitempty"`             // ^((128|192|224|240|248|252|254)\.0\.0\.0)|(255\.(((0|128|192|224|240|248|252|254)\.0\.0)|(255\.(((0|128|192|224|240|248|252|254)\.0)|255\.(0|128|192|224|240|248|252|254)))))$
	WANNetworkGroup                               *string                         `json:"wan_networkgroup,omitempty"`        // WAN[2-9]?|WAN_LTE_FAILOVER
	WANPassword                                   *string                         `json:"x_wan_password,omitempty"`          // [^"' ]+|^$
	WANPppoePasswordEnabled                       bool                            `json:"wan_pppoe_password_enabled"`
	WANPppoeRfc4638Enabled                        bool                            `json:"wan_pppoe_rfc4638_enabled"`
	WANPppoeUsernameEnabled                       bool                            `json:"wan_pppoe_username_enabled"`
	WANPrefixlen                                  *int64                          `json:"wan_prefixlen,omitempty"` // ^([1-9]|[1-8][0-9]|9[0-9]|1[01][0-9]|12[0-8])$|^$
	WANProviderCapabilities                       *NetworkWANProviderCapabilities `json:"wan_provider_capabilities,omitempty"`
	WANSla                                        *string                         `json:"wan_sla,omitempty"`
	WANSmartQDownRate                             *int64                          `json:"wan_smartq_down_rate,omitempty"` // [0-9]{1,9}|1000000000
	WANSmartQEnabled                              bool                            `json:"wan_smartq_enabled"`
	WANSmartQUpRate                               *int64                          `json:"wan_smartq_up_rate,omitempty"` // [0-9]{1,9}|1000000000
	WANType                                       *string                         `json:"wan_type,omitempty"`           // disabled|dhcp|static|pppoe|dslite|map-e,hubspoke|map-e,jpix|map-e,ntt|dslite-over-pppoe
	WANTypeV6                                     *string                         `json:"wan_type_v6,omitempty"`        // disabled|slaac|dhcpv6|static
	WANUsername                                   *string                         `json:"wan_username,omitempty"`       // [^"' ]+|^$
	WANVLAN                                       *int64                          `json:"wan_vlan,omitempty"`           // [0-9]|[1-9][0-9]{1,2}|[1-3][0-9]{3}|40[0-8][0-9]|409[0-4]|^$
	WANVLANEnabled                                bool                            `json:"wan_vlan_enabled"`
	WireguardClientConfigurationFile              *string                         `json:"wireguard_client_configuration_file,omitempty"`
	WireguardClientConfigurationFilename          *string                         `json:"wireguard_client_configuration_filename,omitempty"`
	WireguardClientMode                           *string                         `json:"wireguard_client_mode,omitempty"` // file|manual
	WireguardClientPeerIP                         *string                         `json:"wireguard_client_peer_ip,omitempty"`
	WireguardClientPeerPort                       *int64                          `json:"wireguard_client_peer_port,omitempty"` // ^([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])$
	WireguardClientPeerPublicKey                  *string                         `json:"wireguard_client_peer_public_key,omitempty"`
	WireguardClientPresharedKey                   *string                         `json:"wireguard_client_preshared_key,omitempty"`
	WireguardClientPresharedKeyEnabled            bool                            `json:"wireguard_client_preshared_key_enabled"`
	WireguardInterface                            *string                         `json:"wireguard_interface,omitempty"`                         // wan[2-9]?
	WireguardInterfaceBindingModeIPVersion        *string                         `json:"wireguard_interface_binding_mode_ip_version,omitempty"` // ^(v4|v6)$
	WireguardLocalWANIP                           *string                         `json:"wireguard_local_wan_ip,omitempty"`
	WireguardPrivateKey                           *string                         `json:"x_wireguard_private_key,omitempty"`
	WireguardPublicKey                            *string                         `json:"wireguard_public_key,omitempty"`
}

func (dst *Network) UnmarshalJSON(b []byte) error {
	type Alias Network
	aux := &struct {
		DHCPDEnabled                   *types.Bool   `json:"dhcpd_enabled"`
		DHCPDLeaseTime                 *types.Number `json:"dhcpd_leasetime"`
		DHCPDTimeOffset                *types.Number `json:"dhcpd_time_offset"`
		DHCPDV6LeaseTime               *types.Number `json:"dhcpdv6_leasetime"`
		IGMPGroupmembership            *types.Number `json:"igmp_groupmembership"`
		IGMPMaxresponse                *types.Number `json:"igmp_maxresponse"`
		IGMPMcrtrexpiretime            *types.Number `json:"igmp_mcrtrexpiretime"`
		IPSecDhGroup                   *types.Number `json:"ipsec_dh_group"`
		IPSecEspDhGroup                *types.Number `json:"ipsec_esp_dh_group"`
		IPSecIkeDhGroup                *types.Number `json:"ipsec_ike_dh_group"`
		IPV6RaPreferredLifetime        *types.Number `json:"ipv6_ra_preferred_lifetime"`
		IPV6RaValidLifetime            *types.Number `json:"ipv6_ra_valid_lifetime"`
		InterfaceMtu                   *types.Number `json:"interface_mtu"`
		InternetAccessEnabled          *bool         `json:"internet_access_enabled"`
		LocalPort                      *types.Number `json:"local_port"`
		MssClampMss                    *types.Number `json:"mss_clamp_mss"`
		MssClampMssIPV6                *types.Number `json:"mss_clamp_mss_ipv6"`
		OpenVPNLocalPort               *types.Number `json:"openvpn_local_port"`
		OpenVPNRemotePort              *types.Number `json:"openvpn_remote_port"`
		PptpcRouteDistance             *types.Number `json:"pptpc_route_distance"`
		Priority                       *types.Number `json:"priority"`
		RouteDistance                  *types.Number `json:"route_distance"`
		RoutedLagIDX                   *types.Number `json:"routed_lag_idx"`
		RoutedPortIDX                  *types.Number `json:"routed_port_idx"`
		UidPublicGatewayPort           *types.Number `json:"uid_public_gateway_port"`
		UidVPNMaxConnectionTimeSeconds *types.Number `json:"uid_vpn_max_connection_time_seconds"`
		VLAN                           *types.Number `json:"vlan"`
		VrrpVrid                       *types.Number `json:"vrrp_vrid"`
		WANDHCPCos                     *types.Number `json:"wan_dhcp_cos"`
		WANDHCPv6Cos                   *types.Number `json:"wan_dhcpv6_cos"`
		WANDHCPv6PDSize                *types.Number `json:"wan_dhcpv6_pd_size"`
		WANEgressQOS                   *types.Number `json:"wan_egress_qos"`
		WANFailoverPriority            *types.Number `json:"wan_failover_priority"`
		WANLoadBalanceWeight           *types.Number `json:"wan_load_balance_weight"`
		WANPrefixlen                   *types.Number `json:"wan_prefixlen"`
		WANSmartQDownRate              *types.Number `json:"wan_smartq_down_rate"`
		WANSmartQUpRate                *types.Number `json:"wan_smartq_up_rate"`
		WANVLAN                        *types.Number `json:"wan_vlan"`
		WireguardClientPeerPort        *types.Number `json:"wireguard_client_peer_port"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	dst.DHCPDEnabled = boolValue(aux.DHCPDEnabled)
	if aux.DHCPDLeaseTime != nil {
		if val, err := aux.DHCPDLeaseTime.Int64(); err == nil {
			dst.DHCPDLeaseTime = &val
		} else if string(*aux.DHCPDLeaseTime) == "" {
			var zero int64
			dst.DHCPDLeaseTime = &zero
		}
	}
	if aux.DHCPDTimeOffset != nil {
		if val, err := aux.DHCPDTimeOffset.Int64(); err == nil {
			dst.DHCPDTimeOffset = &val
		} else if string(*aux.DHCPDTimeOffset) == "" {
			var zero int64
			dst.DHCPDTimeOffset = &zero
		}
	}
	if aux.DHCPDV6LeaseTime != nil {
		if val, err := aux.DHCPDV6LeaseTime.Int64(); err == nil {
			dst.DHCPDV6LeaseTime = &val
		} else if string(*aux.DHCPDV6LeaseTime) == "" {
			var zero int64
			dst.DHCPDV6LeaseTime = &zero
		}
	}
	if aux.IGMPGroupmembership != nil {
		if val, err := aux.IGMPGroupmembership.Int64(); err == nil {
			dst.IGMPGroupmembership = &val
		} else if string(*aux.IGMPGroupmembership) == "" {
			// "" means unset; 0 is not a valid value for this field.
			dst.IGMPGroupmembership = nil
		}
	}
	if aux.IGMPMaxresponse != nil {
		if val, err := aux.IGMPMaxresponse.Int64(); err == nil {
			dst.IGMPMaxresponse = &val
		} else if string(*aux.IGMPMaxresponse) == "" {
			// "" means unset; 0 is not a valid value for this field.
			dst.IGMPMaxresponse = nil
		}
	}
	if aux.IGMPMcrtrexpiretime != nil {
		if val, err := aux.IGMPMcrtrexpiretime.Int64(); err == nil {
			dst.IGMPMcrtrexpiretime = &val
		} else if string(*aux.IGMPMcrtrexpiretime) == "" {
			var zero int64
			dst.IGMPMcrtrexpiretime = &zero
		}
	}
	if aux.IPSecDhGroup != nil {
		if val, err := aux.IPSecDhGroup.Int64(); err == nil {
			dst.IPSecDhGroup = &val
		} else if string(*aux.IPSecDhGroup) == "" {
			var zero int64
			dst.IPSecDhGroup = &zero
		}
	}
	if aux.IPSecEspDhGroup != nil {
		if val, err := aux.IPSecEspDhGroup.Int64(); err == nil {
			dst.IPSecEspDhGroup = &val
		} else if string(*aux.IPSecEspDhGroup) == "" {
			var zero int64
			dst.IPSecEspDhGroup = &zero
		}
	}
	if aux.IPSecIkeDhGroup != nil {
		if val, err := aux.IPSecIkeDhGroup.Int64(); err == nil {
			dst.IPSecIkeDhGroup = &val
		} else if string(*aux.IPSecIkeDhGroup) == "" {
			var zero int64
			dst.IPSecIkeDhGroup = &zero
		}
	}
	if aux.IPV6RaPreferredLifetime != nil {
		if val, err := aux.IPV6RaPreferredLifetime.Int64(); err == nil {
			dst.IPV6RaPreferredLifetime = &val
		} else if string(*aux.IPV6RaPreferredLifetime) == "" {
			var zero int64
			dst.IPV6RaPreferredLifetime = &zero
		}
	}
	if aux.IPV6RaValidLifetime != nil {
		if val, err := aux.IPV6RaValidLifetime.Int64(); err == nil {
			dst.IPV6RaValidLifetime = &val
		} else if string(*aux.IPV6RaValidLifetime) == "" {
			var zero int64
			dst.IPV6RaValidLifetime = &zero
		}
	}
	if aux.InterfaceMtu != nil {
		if val, err := aux.InterfaceMtu.Int64(); err == nil {
			dst.InterfaceMtu = &val
		} else if string(*aux.InterfaceMtu) == "" {
			var zero int64
			dst.InterfaceMtu = &zero
		}
	}
	dst.InternetAccessEnabled = emptyBoolToTrue(aux.InternetAccessEnabled)
	if aux.LocalPort != nil {
		if val, err := aux.LocalPort.Int64(); err == nil {
			dst.LocalPort = &val
		} else if string(*aux.LocalPort) == "" {
			var zero int64
			dst.LocalPort = &zero
		}
	}
	if aux.MssClampMss != nil {
		if val, err := aux.MssClampMss.Int64(); err == nil {
			dst.MssClampMss = &val
		} else if string(*aux.MssClampMss) == "" {
			var zero int64
			dst.MssClampMss = &zero
		}
	}
	if aux.MssClampMssIPV6 != nil {
		if val, err := aux.MssClampMssIPV6.Int64(); err == nil {
			dst.MssClampMssIPV6 = &val
		} else if string(*aux.MssClampMssIPV6) == "" {
			var zero int64
			dst.MssClampMssIPV6 = &zero
		}
	}
	if aux.OpenVPNLocalPort != nil {
		if val, err := aux.OpenVPNLocalPort.Int64(); err == nil {
			dst.OpenVPNLocalPort = &val
		} else if string(*aux.OpenVPNLocalPort) == "" {
			var zero int64
			dst.OpenVPNLocalPort = &zero
		}
	}
	if aux.OpenVPNRemotePort != nil {
		if val, err := aux.OpenVPNRemotePort.Int64(); err == nil {
			dst.OpenVPNRemotePort = &val
		} else if string(*aux.OpenVPNRemotePort) == "" {
			var zero int64
			dst.OpenVPNRemotePort = &zero
		}
	}
	if aux.PptpcRouteDistance != nil {
		if val, err := aux.PptpcRouteDistance.Int64(); err == nil {
			dst.PptpcRouteDistance = &val
		} else if string(*aux.PptpcRouteDistance) == "" {
			// "" means unset; 0 is not a valid value for this field.
			dst.PptpcRouteDistance = nil
		}
	}
	if aux.Priority != nil {
		if val, err := aux.Priority.Int64(); err == nil {
			dst.Priority = &val
		} else if string(*aux.Priority) == "" {
			var zero int64
			dst.Priority = &zero
		}
	}
	if aux.RouteDistance != nil {
		if val, err := aux.RouteDistance.Int64(); err == nil {
			dst.RouteDistance = &val
		} else if string(*aux.RouteDistance) == "" {
			// "" means unset; 0 is not a valid value for this field.
			dst.RouteDistance = nil
		}
	}
	if aux.RoutedLagIDX != nil {
		if val, err := aux.RoutedLagIDX.Int64(); err == nil {
			dst.RoutedLagIDX = &val
		} else if string(*aux.RoutedLagIDX) == "" {
			var zero int64
			dst.RoutedLagIDX = &zero
		}
	}
	if aux.RoutedPortIDX != nil {
		if val, err := aux.RoutedPortIDX.Int64(); err == nil {
			dst.RoutedPortIDX = &val
		} else if string(*aux.RoutedPortIDX) == "" {
			var zero int64
			dst.RoutedPortIDX = &zero
		}
	}
	if aux.UidPublicGatewayPort != nil {
		if val, err := aux.UidPublicGatewayPort.Int64(); err == nil {
			dst.UidPublicGatewayPort = &val
		} else if string(*aux.UidPublicGatewayPort) == "" {
			var zero int64
			dst.UidPublicGatewayPort = &zero
		}
	}
	if aux.UidVPNMaxConnectionTimeSeconds != nil {
		if val, err := aux.UidVPNMaxConnectionTimeSeconds.Int64(); err == nil {
			dst.UidVPNMaxConnectionTimeSeconds = &val
		} else if string(*aux.UidVPNMaxConnectionTimeSeconds) == "" {
			var zero int64
			dst.UidVPNMaxConnectionTimeSeconds = &zero
		}
	}
	if aux.VLAN != nil {
		if val, err := aux.VLAN.Int64(); err == nil {
			dst.VLAN = &val
		} else if string(*aux.VLAN) == "" {
			// "" means unset; 0 is not a valid value for this field.
			dst.VLAN = nil
		}
	}
	if aux.VrrpVrid != nil {
		if val, err := aux.VrrpVrid.Int64(); err == nil {
			dst.VrrpVrid = &val
		} else if string(*aux.VrrpVrid) == "" {
			var zero int64
			dst.VrrpVrid = &zero
		}
	}
	if aux.WANDHCPCos != nil {
		if val, err := aux.WANDHCPCos.Int64(); err == nil {
			dst.WANDHCPCos = &val
		} else if string(*aux.WANDHCPCos) == "" {
			var zero int64
			dst.WANDHCPCos = &zero
		}
	}
	if aux.WANDHCPv6Cos != nil {
		if val, err := aux.WANDHCPv6Cos.Int64(); err == nil {
			dst.WANDHCPv6Cos = &val
		} else if string(*aux.WANDHCPv6Cos) == "" {
			var zero int64
			dst.WANDHCPv6Cos = &zero
		}
	}
	if aux.WANDHCPv6PDSize != nil {
		if val, err := aux.WANDHCPv6PDSize.Int64(); err == nil {
			dst.WANDHCPv6PDSize = &val
		} else if string(*aux.WANDHCPv6PDSize) == "" {
			// "" means unset; 0 is not a valid value for this field.
			dst.WANDHCPv6PDSize = nil
		}
	}
	if aux.WANEgressQOS != nil {
		if val, err := aux.WANEgressQOS.Int64(); err == nil {
			dst.WANEgressQOS = &val
		} else if string(*aux.WANEgressQOS) == "" {
			// "" means unset; 0 is not a valid value for this field.
			dst.WANEgressQOS = nil
		}
	}
	if aux.WANFailoverPriority != nil {
		if val, err := aux.WANFailoverPriority.Int64(); err == nil {
			dst.WANFailoverPriority = &val
		} else if string(*aux.WANFailoverPriority) == "" {
			var zero int64
			dst.WANFailoverPriority = &zero
		}
	}
	if aux.WANLoadBalanceWeight != nil {
		if val, err := aux.WANLoadBalanceWeight.Int64(); err == nil {
			dst.WANLoadBalanceWeight = &val
		} else if string(*aux.WANLoadBalanceWeight) == "" {
			// "" means unset; 0 is not a valid value for this field.
			dst.WANLoadBalanceWeight = nil
		}
	}
	if aux.WANPrefixlen != nil {
		if val, err := aux.WANPrefixlen.Int64(); err == nil {
			dst.WANPrefixlen = &val
		} else if string(*aux.WANPrefixlen) == "" {
			// "" means unset; 0 is not a valid value for this field.
			dst.WANPrefixlen = nil
		}
	}
	if aux.WANSmartQDownRate != nil {
		if val, err := aux.WANSmartQDownRate.Int64(); err == nil {
			dst.WANSmartQDownRate = &val
		} else if string(*aux.WANSmartQDownRate) == "" {
			var zero int64
			dst.WANSmartQDownRate = &zero
		}
	}
	if aux.WANSmartQUpRate != nil {
		if val, err := aux.WANSmartQUpRate.Int64(); err == nil {
			dst.WANSmartQUpRate = &val
		} else if string(*aux.WANSmartQUpRate) == "" {
			var zero int64
			dst.WANSmartQUpRate = &zero
		}
	}
	if aux.WANVLAN != nil {
		if val, err := aux.WANVLAN.Int64(); err == nil {
			dst.WANVLAN = &val
		} else if string(*aux.WANVLAN) == "" {
			var zero int64
			dst.WANVLAN = &zero
		}
	}
	if aux.WireguardClientPeerPort != nil {
		if val, err := aux.WireguardClientPeerPort.Int64(); err == nil {
			dst.WireguardClientPeerPort = &val
		} else if string(*aux.WireguardClientPeerPort) == "" {
			var zero int64
			dst.WireguardClientPeerPort = &zero
		}
	}

	return nil
}

type NetworkIGMPQuerierSwitches struct {
	QuerierAddress string  `json:"querier_address"`      // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	SwitchMAC      *string `json:"switch_mac,omitempty"` // ^([0-9A-Fa-f]{2}[:]){5}([0-9A-Fa-f]{2})$
}

func (dst *NetworkIGMPQuerierSwitches) UnmarshalJSON(b []byte) error {
	type Alias NetworkIGMPQuerierSwitches
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}

	return nil
}

type NetworkNATOutboundIPAddresses struct {
	IPAddress       string   `json:"ip_address"`                  // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	IPAddressPool   []string `json:"ip_address_pool,omitempty"`   // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])-(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	Mode            *string  `json:"mode,omitempty"`              // all|ip_address|ip_address_pool
	WANNetworkGroup *string  `json:"wan_network_group,omitempty"` // WAN[2-9]?
}

func (dst *NetworkNATOutboundIPAddresses) UnmarshalJSON(b []byte) error {
	type Alias NetworkNATOutboundIPAddresses
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}

	return nil
}

type NetworkWANDHCPOptions struct {
	OptionNumber *int64  `json:"optionNumber,omitempty"` // ([1-9]|[1-8][0-9]|9[0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-4])
	Value        *string `json:"value,omitempty"`
}

func (dst *NetworkWANDHCPOptions) UnmarshalJSON(b []byte) error {
	type Alias NetworkWANDHCPOptions
	aux := &struct {
		OptionNumber *types.Number `json:"optionNumber"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.OptionNumber != nil {
		if val, err := aux.OptionNumber.Int64(); err == nil {
			dst.OptionNumber = &val
		} else if string(*aux.OptionNumber) == "" {
			var zero int64
			dst.OptionNumber = &zero
		}
	}

	return nil
}

type NetworkWANDHCPv6Options struct {
	OptionNumber *int64  `json:"optionNumber,omitempty"` // (1|11|15|16|17)
	Value        *string `json:"value,omitempty"`
}

func (dst *NetworkWANDHCPv6Options) UnmarshalJSON(b []byte) error {
	type Alias NetworkWANDHCPv6Options
	aux := &struct {
		OptionNumber *types.Number `json:"optionNumber"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.OptionNumber != nil {
		if val, err := aux.OptionNumber.Int64(); err == nil {
			dst.OptionNumber = &val
		} else if string(*aux.OptionNumber) == "" {
			var zero int64
			dst.OptionNumber = &zero
		}
	}

	return nil
}

type NetworkWANProviderCapabilities struct {
	DownloadKilobitsPerSecond *int64 `json:"download_kilobits_per_second,omitempty"` // ^[1-9][0-9]*$
	UploadKilobitsPerSecond   *int64 `json:"upload_kilobits_per_second,omitempty"`   // ^[1-9][0-9]*$
}

func (dst *NetworkWANProviderCapabilities) UnmarshalJSON(b []byte) error {
	type Alias NetworkWANProviderCapabilities
	aux := &struct {
		DownloadKilobitsPerSecond *types.Number `json:"download_kilobits_per_second"`
		UploadKilobitsPerSecond   *types.Number `json:"upload_kilobits_per_second"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.DownloadKilobitsPerSecond != nil {
		if val, err := aux.DownloadKilobitsPerSecond.Int64(); err == nil {
			dst.DownloadKilobitsPerSecond = &val
		} else if string(*aux.DownloadKilobitsPerSecond) == "" {
			var zero int64
			dst.DownloadKilobitsPerSecond = &zero
		}
	}
	if aux.UploadKilobitsPerSecond != nil {
		if val, err := aux.UploadKilobitsPerSecond.Int64(); err == nil {
			dst.UploadKilobitsPerSecond = &val
		} else if string(*aux.UploadKilobitsPerSecond) == "" {
			var zero int64
			dst.UploadKilobitsPerSecond = &zero
		}
	}

	return nil
}

func (c *ApiClient) listNetwork(
	ctx context.Context,
	site string,
	query ...map[string]string,
) ([]Network, error) {
	var respBody struct {
		Meta meta      `json:"meta"`
		Data []Network `json:"data"`
	}

	err := c.do(
		ctx,
		http.MethodGet,
		fmt.Sprintf("api/s/%s/rest/networkconf", site),
		nil,
		&respBody,
		query...,
	)
	if err != nil {
		return nil, err
	}
	return respBody.Data, nil
}

func (c *ApiClient) getNetwork(
	ctx context.Context,
	site string,
	id string,
) (*Network, error) {
	var respBody struct {
		Meta meta      `json:"meta"`
		Data []Network `json:"data"`
	}
	err := c.do(
		ctx,
		http.MethodGet,
		fmt.Sprintf("api/s/%s/rest/networkconf/%s", site, id),
		nil,
		&respBody,
	)
	if err != nil {
		return nil, err
	}
	if len(respBody.Data) != 1 {
		return nil, &NotFoundError{}
	}

	d := respBody.Data[0]
	return &d, nil
}

func (c *ApiClient) deleteNetwork(
	ctx context.Context,
	site string,
	id string,
) error {
	err := c.do(
		ctx,
		http.MethodDelete,
		fmt.Sprintf("api/s/%s/rest/networkconf/%s", site, id),
		struct{}{},
		nil,
	)
	if err != nil {
		return err
	}
	return nil
}

func (c *ApiClient) createNetwork(
	ctx context.Context,
	site string,
	d *Network,
) (*Network, error) {
	var respBody struct {
		Meta meta      `json:"meta"`
		Data []Network `json:"data"`
	}

	err := c.do(
		ctx,
		http.MethodPost,
		fmt.Sprintf("api/s/%s/rest/networkconf", site),
		d,
		&respBody,
	)
	if err != nil {
		return nil, err
	}

	if len(respBody.Data) != 1 {
		return nil, &NotFoundError{}
	}

	res := respBody.Data[0]

	return &res, nil
}

func (c *ApiClient) updateNetwork(
	ctx context.Context,
	site string,
	d *Network,
) (*Network, error) {
	var respBody struct {
		Meta meta      `json:"meta"`
		Data []Network `json:"data"`
	}
	err := c.do(
		ctx,
		http.MethodPut,
		fmt.Sprintf("api/s/%s/rest/networkconf/%s", site, d.ID),
		d,
		&respBody,
	)
	if err != nil {
		return nil, err
	}

	// UDM SE API returns empty data array on successful PUT.
	// In that case, fetch the updated resource via GET.
	if len(respBody.Data) == 0 {
		return c.getNetwork(ctx, site, d.ID)
	}

	if len(respBody.Data) != 1 {
		return nil, &NotFoundError{}
	}

	res := respBody.Data[0]

	return &res, nil
}
