package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"text/template"
	"unicode"

	"github.com/hashicorp/go-version"
	"github.com/iancoleman/strcase"
	"github.com/ubiquiti-community/go-unifi/internal/fields"
)

type replacement struct {
	Old string
	New string
}

var fieldReps = []replacement{
	{"Dhcpdv6", "DHCPDV6"},

	{"Dhcpd", "DHCPD"},
	{"Idx", "IDX"},
	{"Ipsec", "IPSec"},
	{"Ipv6", "IPV6"},
	{"Openvpn", "OpenVPN"},
	{"Tftp", "TFTP"},
	{"Wlangroup", "WLANGroup"},

	{"FrrBgpdConfig", "Config"},
	{"BgpConfig", "BGPConfig"},

	{"Bc", "Broadcast"},
	{"Dhcp", "DHCP"},
	{"Dns", "DNS"},
	{"Dpi", "DPI"},
	{"Dtim", "DTIM"},
	{"Firewallgroup", "FirewallGroup"},
	{"Fixedip", "FixedIP"},
	{"Icmp", "ICMP"},
	{"Id", "ID"},
	{"Igmp", "IGMP"},
	{"Ip", "IP"},
	{"Leasetime", "LeaseTime"},
	{"Mac", "MAC"},
	{"Mcastenhance", "MulticastEnhance"},
	{"Minrssi", "MinRSSI"},
	{"Monthdays", "MonthDays"},
	{"Nat", "NAT"},
	{"Networkconf", "Network"},
	{"Networkgroup", "NetworkGroup"},
	{"Pd", "PD"},
	{"Pmf", "PMF"},
	{"pnp", "PnP"},
	{"Portconf", "PortProfile"},
	{"Qos", "QOS"},
	{"Radiusprofile", "RADIUSProfile"},
	{"Radius", "RADIUS"},
	{"Ssid", "SSID"},
	{"Smartq", "SmartQ"},
	{"Startdate", "StartDate"},
	{"Starttime", "StartTime"},
	{"Stopdate", "StopDate"},
	{"Stoptime", "StopTime"},
	{"Supression", "Suppression"}, //nolint:misspell
	{"Tcp", "TCP"},
	{"Udp", "UDP"},
	{"Usergroup", "UserGroup"},
	{"Utc", "UTC"},
	{"Vlan", "VLAN"},
	{"Vpn", "VPN"},
	{"Wan", "WAN"},
	{"Wep", "WEP"},
	{"Wlan", "WLAN"},
	{"Wpa", "WPA"},
	{"XWireguardPrivateKey", "WireguardPrivateKey"},
	{"XSsh", "SSH"},
	{"XMgmt", "Mgmt"},
	{"UnifiIDp", "UniFiIdentityProvider"},
	{"PortStop", "Stop"},
	{"PortStart", "Start"},
	{"IPStart", "Start"},
	{"IPStop", "Stop"},
	{"IPVersion", "Version"},
	{"IPOrSubnet", "Address"},
	{"WireguardInterfaceBindingModeVersion", "WireguardInterfaceBindingModeIPVersion"},
}

var fileReps = []replacement{
	{"WlanConf", "WLAN"},
	{"Dhcp", "DHCP"},
	{"Wlan", "WLAN"},
	{"NetworkConf", "Network"},
	{"PortConf", "PortProfile"},
	{"RadiusProfile", "RADIUSProfile"},
	{"ApGroups", "APGroup"},
	{"DnsRecord", "DNSRecord"},
	{"BgpConfig", "BGPConfig"},
	{"User", "Client"},
	{"UserGroup", "ClientGroup"},
}

type ResourceInfo struct {
	StructName   string
	ResourcePath string
	// CreateSuffix is appended to ResourcePath for the create POST, for v2
	// resources whose create endpoint is not the collection itself.
	CreateSuffix   string
	Types          map[string]*FieldInfo
	FieldProcessor func(name string, f *FieldInfo) error
}

type FieldInfo struct {
	FieldName           string
	JSONName            string
	FieldType           string
	IsPointer           bool
	FieldValidation     string
	OmitEmpty           bool
	IsArray             bool
	Fields              map[string]*FieldInfo
	CustomUnmarshalType string
	CustomUnmarshalFunc string
}

// EmptyStringIsNil reports whether a numeric field the controller stores as
// "" should decode to nil rather than to a pointer to 0. That is the case when
// the field's validation accepts the empty string but rejects 0 (e.g.
// wan_egress_qos, `[1-7]|^$`): decoding "" as 0 would make a later update
// re-send 0, which the controller rejects with api.err.InvalidPayload (#105).
// Fields whose validation accepts 0, or that carry no validation, keep the
// historical "" -> 0 mapping.
func (f *FieldInfo) EmptyStringIsNil() bool {
	if f.FieldValidation == "" {
		return false
	}
	re, err := regexp.Compile(`^(?:` + f.FieldValidation + `)$`)
	if err != nil {
		return false
	}
	return re.MatchString("") && !re.MatchString("0")
}

// clearNativeNetworkOmitEmpty keeps native_networkconf_id serialized even when
// empty. The controller treats an explicit "" as "set the native network to
// None", but the default codegen marks the string omitempty, so "" is dropped
// from the body and clearing the native VLAN silently no-ops (#383). Applied to
// PortProfile (the reported case). The same field on DevicePortOverrides is a
// nested type that resource FieldProcessors do not reach, so it is unaffected.
func clearNativeNetworkOmitEmpty(name string, f *FieldInfo) error {
	if name == "NATiveNetworkID" {
		f.OmitEmpty = false
	}
	return nil
}

func NewResource(structName string, resourcePath string) *ResourceInfo {
	baseType := NewFieldInfo(structName, resourcePath, "struct", "", false, false, false, "")
	resource := &ResourceInfo{
		StructName:   structName,
		ResourcePath: resourcePath,
		Types: map[string]*FieldInfo{
			structName: baseType,
		},
		FieldProcessor: func(name string, f *FieldInfo) error { return nil },
	}

	// Since template files iterate through map keys in sorted order, these initial fields
	// are named such that they stay at the top for consistency. The spacer items create a
	// blank line in the resulting generated file.
	//
	// This hack is here for stability of the generatd code, but can be removed if desired.
	baseType.Fields = map[string]*FieldInfo{
		"   ID":      NewFieldInfo("ID", "_id", fields.String, "", true, false, false, ""),
		"   SiteID":  NewFieldInfo("SiteID", "site_id", fields.String, "", true, false, false, ""),
		"   _Spacer": nil,

		"  Hidden":   NewFieldInfo("Hidden", "attr_hidden", fields.Bool, "", true, false, false, ""),
		"  HiddenID": NewFieldInfo("HiddenID", "attr_hidden_id", fields.String, "", true, false, false, ""),
		"  NoDelete": NewFieldInfo("NoDelete", "attr_no_delete", fields.Bool, "", true, false, false, ""),
		"  NoEdit":   NewFieldInfo("NoEdit", "attr_no_edit", fields.Bool, "", true, false, false, ""),
		"  _Spacer":  nil,

		" _Spacer": nil,
	}

	switch {
	case resource.IsSetting():
		resource.ResourcePath = strcase.ToSnake(strings.TrimPrefix(structName, "Setting"))
		baseType.Fields[" Key"] = NewFieldInfo("Key", "key", fields.String, "", false, false, false, "")
		switch resource.StructName {
		case "SettingNtp":
			resource.FieldProcessor = func(name string, f *FieldInfo) error {
				switch name {
				case "NtpServer1", "NtpServer2", "NtpServer3", "NtpServer4":
					// Nil omits the server; a pointer to "" clears it.
					f.OmitEmpty = true
					f.IsPointer = true
				}
				return nil
			}
		case "SettingUsg":
			// Removed in v7, retaining for backwards compatibility
			baseType.Fields["MdnsEnabled"] = NewFieldInfo("MdnsEnabled", "mdns_enabled", fields.Bool, "", false, false, false, "")
		case "SettingMdns":
			// UniFi Network 10.x selects the networks mDNS is reflected on with
			// these two keys; the ace.jar field spec predates them.
			baseType.Fields["EnabledFor"] = NewFieldInfo("EnabledFor", "enabled_for", fields.String, "all|some|none", true, false, false, "")
			baseType.Fields["EnabledForNetworkIDs"] = NewFieldInfo("EnabledForNetworkIDs", "enabled_for_network_ids", fields.String, "", true, true, false, "")
		case "SettingIps":
			// Ad blocking is a site-wide switch plus the networks it applies to.
			// Network 10.x and 11 controllers store both keys on the ips
			// setting, but the ace.jar field spec has neither. The switch is a
			// pointer and the list omitempty, so a caller that never read them
			// does not send them.
			adBlocking := NewFieldInfo("AdBlockingConfigurations", "ad_blocking_configurations", "SettingIpsAdBlockingConfigurations", "", true, true, false, "")
			adBlocking.Fields = map[string]*FieldInfo{
				"NetworkID": NewFieldInfo("NetworkID", "network_id", fields.String, "", true, false, false, ""),
			}
			baseType.Fields["AdBlockingConfigurations"] = adBlocking
			resource.Types["SettingIpsAdBlockingConfigurations"] = adBlocking
			baseType.Fields["AdBlockingEnabled"] = NewFieldInfo("AdBlockingEnabled", "ad_blocking_enabled", fields.Bool, "", true, false, true, "")
		case "SettingRadioAi":
			// Present on 10.x controllers, absent from the ace.jar field spec.
			// A pointer so that a controller without the key is not sent false.
			baseType.Fields["AutoEnabled"] = NewFieldInfo("AutoEnabled", "auto_enabled", fields.Bool, "", true, false, true, "")
		}
	case resource.StructName == "DNSRecord":
		resource.ResourcePath = "static-dns"
	case resource.StructName == "FirewallZone":
		resource.ResourcePath = "firewall/zone"
		resource.FieldProcessor = func(name string, f *FieldInfo) error {
			// default_zone is server-computed/read-only. Sending it in the
			// create body makes UniFi Network 10.4.x reject the POST with
			// "Unrecognized field default_zone" (terraform-provider-unifi#310).
			// Make it a *bool with omitempty so an unset value is omitted.
			if name == "DefaultZone" {
				f.OmitEmpty = true
				f.IsPointer = true
			}
			// network_ids must always be present in the create body. The v2
			// firewall/zone POST returns HTTP 500 when the field is omitted
			// entirely, and the default codegen marks slices omitempty — which
			// drops an empty []string and breaks creating a zone that has no
			// networks assigned yet. Keep it always serialized so an empty list
			// is sent as "network_ids":[] (which the controller accepts).
			if name == "NetworkIDs" {
				f.OmitEmpty = false
			}
			return nil
		}
	case resource.StructName == "OSPFRouter":
		resource.ResourcePath = "ospf/router"
	case resource.StructName == "FirewallPolicy":
		resource.ResourcePath = "firewall-policies"
		resource.FieldProcessor = func(name string, f *FieldInfo) error {
			// time_all_day is semantically different when absent versus false:
			// most ALWAYS schedules omit it, while legacy schedules can retain an
			// explicit false value alongside stale timing metadata. Preserve that
			// wire-level distinction so clients can round-trip or normalize it.
			if name == "TimeAllDay" {
				f.OmitEmpty = true
				f.IsPointer = true
			}
			// The source/destination `port` is not a single number: the
			// firmware stores and expects it as a string, and it may carry a
			// comma-separated list (e.g. "80,443"). Model it as a string and
			// decode either wire form (bare number or quoted string) through
			// types.Number. An empty string is dropped by omitempty, which is
			// what the controller expects for port_matching_type ANY
			// (terraform-provider-unifi #288, #286).
			if name == "Port" {
				f.FieldType = fields.String
				f.IsPointer = false
				f.OmitEmpty = true
				f.FieldValidation = ""
				f.CustomUnmarshalType = fields.Number
				f.CustomUnmarshalFunc = ""
			}
			return nil
		}
	case resource.StructName == "TrafficRoute":
		resource.ResourcePath = "trafficroutes"
	case resource.StructName == "QOSRule":
		resource.ResourcePath = "qos-rules"
	case resource.StructName == "ContentFiltering":
		resource.ResourcePath = "content-filtering"
		resource.CreateSuffix = "/create"
	case resource.StructName == "Network":
		// Removed from the 10.x field spec, retaining for backwards
		// compatibility with pre-10.x controllers (mirrors SettingUsg above).
		baseType.Fields["MdnsEnabled"] = NewFieldInfo("MdnsEnabled", "mdns_enabled", fields.Bool, "", false, false, false, "")
		baseType.Fields["WANEgressQOSEnabled"] = NewFieldInfo("WANEgressQOSEnabled", "wan_egress_qos_enabled", fields.Bool, "", true, false, true, "")
		baseType.Fields["UPnPEnabled"] = NewFieldInfo("UPnPEnabled", "upnp_enabled", fields.Bool, "", true, false, true, "")
		baseType.Fields["UPnPWANInterface"] = NewFieldInfo("UPnPWANInterface", "upnp_wan_interface", fields.String, "", true, false, true, "")
		baseType.Fields["UPnPNatPMPEnabled"] = NewFieldInfo("UPnPNatPMPEnabled", "upnp_nat_pmp_enabled", fields.Bool, "", true, false, true, "")
		baseType.Fields["UPnPSecureMode"] = NewFieldInfo("UPnPSecureMode", "upnp_secure_mode", fields.Bool, "", true, false, true, "")
		baseType.Fields["IPAliases"] = NewFieldInfo("IPAliases", "ip_aliases", fields.String, "", true, true, false, "")
		baseType.Fields["DHCPRelayServers"] = NewFieldInfo("DHCPRelayServers", "dhcp_relay_servers", fields.String, "", true, true, false, "")
		baseType.Fields["WireguardInterfaceBindingModeIPVersion"] = NewFieldInfo(
			"WireguardInterfaceBindingModeIPVersion",
			"wireguard_interface_binding_mode_ip_version",
			fields.String,
			"v4|v6",
			true,
			false,
			true,
			"",
		)
	case resource.StructName == "Device":
		baseType.Fields["PortTable"] = NewFieldInfo("PortTable", "port_table", "[]DevicePortTable", "", true, false, false, "")
		baseType.Fields[" MAC"] = NewFieldInfo("MAC", "mac", fields.String, "", true, false, false, "")
		baseType.Fields["Adopted"] = NewFieldInfo("Adopted", "adopted", fields.Bool, "", false, false, false, "")
		baseType.Fields["Model"] = NewFieldInfo("Model", "model", fields.String, "", true, false, false, "")
		baseType.Fields["State"] = NewFieldInfo("State", "state", "DeviceState", "", false, false, false, "")
		baseType.Fields["Type"] = NewFieldInfo("Type", "type", fields.String, "", true, false, false, "")
		baseType.Fields["InformIP"] = NewFieldInfo("InformIP", "inform_ip", fields.String, "", true, false, false, "")
		baseType.Fields["IP"] = NewFieldInfo("IP", "ip", fields.String, "", true, false, false, "")
	case resource.StructName == "PortProfile":
		resource.FieldProcessor = clearNativeNetworkOmitEmpty
		// Network 10.6.109 renamed ld_mode to ld_status in the field spec;
		// retain ld_mode for pre-10.6.109 controllers. omitempty so a newer
		// controller is not sent the old key unless a caller sets it.
		baseType.Fields["LdMode"] = NewFieldInfo("LdMode", "ld_mode", fields.Bool, "", true, false, false, "")
	case resource.StructName == "Client":
		baseType.Fields[" DisplayName"] = NewFieldInfo("DisplayName", "display_name", fields.String, "non-generated field", true, false, false, "")
		// The controller reports the client's most recent IP on /rest/user but
		// ace.jar has no schema for it; surface it as a read-only field.
		baseType.Fields["LastIP"] = NewFieldInfo("LastIP", "last_ip", fields.String, "non-generated field", true, false, false, "")
		// The device type the client was manually set to ("Change Device Type"
		// in the UI). ace.jar has no schema for it. UniFi Network 11 sends a
		// numeric string ("3263") where earlier controllers sent a number;
		// types.Number decodes both. Set it with OverrideClientFingerprint.
		baseType.Fields["DevIdOverride"] = NewFieldInfo("DevIdOverride", "dev_id_override", fields.Int, "non-generated field", true, false, true, fields.Number)
	case resource.StructName == "WLAN":
		// this field removed in v6, retaining for backwards compatibility
		baseType.Fields["WLANGroupID"] = NewFieldInfo("WLANGroupID", "wlangroup_id", fields.String, "", true, false, false, "")
	case resource.StructName == "BGPConfig":
		resource.ResourcePath = "bgp/config"
	}

	return resource
}

func NewFieldInfo(
	fieldName string,
	jsonName string,
	fieldType string,
	fieldValidation string,
	omitempty bool,
	isArray bool,
	isPointer bool,
	customUnmarshalType string,
) *FieldInfo {
	return &FieldInfo{
		FieldName:           fieldName,
		JSONName:            jsonName,
		FieldType:           fieldType,
		FieldValidation:     fieldValidation,
		OmitEmpty:           omitempty,
		IsArray:             isArray,
		IsPointer:           isPointer,
		CustomUnmarshalType: customUnmarshalType,
	}
}

func cleanName(name string, reps []replacement) string {
	for _, rep := range reps {
		name = strings.ReplaceAll(name, rep.Old, rep.New)
	}

	if strings.HasPrefix(name, "X") && len(name) > 1 && unicode.IsUpper(rune(name[1])) {
		name = name[1:]
	}

	return name
}

func usage() {
	fmt.Printf("Usage: %s [OPTIONS] version\n", path.Base(os.Args[0]))
	flag.PrintDefaults()
}

func main() {
	flag.Usage = usage
	outputDirFlag := flag.String(
		"output-dir",
		"unifi",
		"The output directory of the generated Go code",
	)
	downloadOnly := flag.Bool(
		"download-only",
		false,
		"Only download and build the fields JSON directory, do not generate",
	)
	useLatestVersion := flag.Bool("latest", false, "Use the latest available version")
	generateSpec := flag.Bool(
		"generate-spec",
		false,
		"Generate Terraform provider specification JSON file",
	)
	specOutputPath := flag.String(
		"spec-output",
		"specification.json",
		"Output path for the Terraform provider specification JSON file",
	)

	flag.Parse()

	specifiedVersion := flag.Arg(0)
	if specifiedVersion != "" && *useLatestVersion {
		fmt.Print("error: cannot specify version with latest\n\n")
		usage()
		os.Exit(1)
	} else if specifiedVersion == "" && !*useLatestVersion {
		fmt.Print("error: must specify version or latest\n\n")
		usage()
		os.Exit(1)
	}

	var unifiVersion *version.Version
	var unifiDownloadUrl *url.URL
	var err error

	if *useLatestVersion {
		unifiVersion, unifiDownloadUrl, err = latestUnifiVersion()
		if err != nil {
			panic(err)
		}
	} else {
		unifiVersion, err = version.NewVersion(specifiedVersion)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		unifiDownloadUrl, err = url.Parse(fmt.Sprintf("https://dl.ui.com/unifi/%s/unifi_sysvinit_all.deb", unifiVersion))
		if err != nil {
			panic(err)
		}
	}

	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		panic("Unable to get the current filename")
	}

	versionBaseDir := filepath.Dir(filename)

	fieldsDir := filepath.Join(versionBaseDir, fmt.Sprintf("v%s", unifiVersion))

	outDir := filepath.Join(wd, *outputDirFlag)

	if err := DownloadAndExtract(unifiDownloadUrl, fieldsDir); err != nil {
		panic(err)
	}

	if *downloadOnly {
		fmt.Println("Fields JSON ready!")
		os.Exit(0)
	}

	fieldsFiles, err := os.ReadDir(fieldsDir)
	if err != nil {
		panic(err)
	}

	// Initialize specification generator
	specGen := NewSpecificationGenerator("unifi")

	for _, fieldsFile := range fieldsFiles {
		name := fieldsFile.Name()
		ext := filepath.Ext(name)

		switch name {
		case "AuthenticationRequest.json", "Setting.json", "Wall.json":
			continue
		}

		if filepath.Ext(name) != ".json" {
			continue
		}

		name = name[:len(name)-len(ext)]

		urlPath := strings.ToLower(name)
		structName := cleanName(name, fileReps)

		// For settings, create a cleaner filename without "setting_" prefix
		goFile := strcase.ToSnake(structName) + ".generated.go"
		if after, ok0 := strings.CutPrefix(structName, "Setting"); ok0 {
			// Remove "Setting" prefix for the file name
			cleanStructName := after
			goFile = strcase.ToSnake(cleanStructName) + ".generated.go"
		}
		fieldsFilePath := filepath.Join(fieldsDir, fieldsFile.Name())
		b, err := os.ReadFile(fieldsFilePath)
		if err != nil {
			fmt.Printf("skipping file %s: %s", fieldsFile.Name(), err)
			continue
		}

		resource := NewResource(structName, urlPath)

		switch resource.StructName {
		case "Account":
			resource.FieldProcessor = func(name string, f *FieldInfo) error {
				switch name {
				case "IP", "NetworkID":
					f.OmitEmpty = true
				}
				return nil
			}
		case "ChannelPlan":
			resource.FieldProcessor = func(name string, f *FieldInfo) error {
				switch name {
				case "Channel", "BackupChannel", "TxPower":
					if f.FieldType == fields.String {
						f.CustomUnmarshalType = fields.Number
					}
				}
				return nil
			}
		case "Device":
			resource.FieldProcessor = func(name string, f *FieldInfo) error {
				switch name {
				case "X", "Y":
					f.FieldType = "float64"
				case "StpPriority":
					f.FieldType = fields.Int
					f.CustomUnmarshalType = fields.Number
				case "ConfigNetwork", "EtherLighting", "MbbOverrides", "NutServer", "RpsOverride", "QOSProfile":
					f.IsPointer = true
				case "Ht":
					// Field within DeviceRadioTable nested type
					f.CustomUnmarshalType = "types.Number"
					f.CustomUnmarshalFunc = "types.ToInt64Pointer"
				case "Channel", "TxPower":
					// String fields in DeviceRadioTable that newer controllers
					// (UniFi 10.x) return as numbers; accept either form.
					if f.FieldType == fields.String {
						f.CustomUnmarshalType = fields.Number
					}
				// port_overrides is a full-replace array: a key the PUT leaves out resets
				// to the controller default, and omitempty drops a plain false. Pointers
				// keep an explicit false on the wire and let a decoded false survive the
				// provider's merge (terraform-provider-unifi#567). These names occur only
				// in DevicePortOverrides within Device.
				case "Autoneg", "EeeEnabled", "EgressRateLimitKbpsEnabled", "FlowControlEnabled",
					"FullDuplex", "Isolation", "LdMode", "LdStatus", "LinkDebounceAuto", "LldpmedEnabled",
					"LldpmedNotifyEnabled", "PortKeepaliveEnabled", "PortSecurityEnabled",
					"PrecisionTimeProtocolEnabled", "SdWANUnderlayPort", "StablePortEnabled",
					"StormctrlBroadcastastEnabled", "StormctrlMcastEnabled", "StormctrlUcastEnabled",
					"StpBpduGuardEnabled", "StpPortMode", "StpUplink":
					f.IsPointer = true
				}

				f.OmitEmpty = true
				switch name {
				case "PortOverrides":
					f.OmitEmpty = false
				// config_network is a full replace on the controller: a key the
				// PUT body leaves out is *deleted* from the stored object rather
				// than left untouched. With omitempty, the ordinary values -
				// bonding_enabled=false, an empty dns2 - are dropped from the body,
				// so the controller removes them; they then read back as null and
				// the apply fails with "inconsistent result after apply"
				// (terraform-provider-unifi#542). Measured on a UCG-Fiber running
				// Network 10.6.106: a config_network write without those two keys
				// removed them from the stored object, and re-sending them
				// explicitly restored it. The string fields carry the mirror
				// hazard: clearing one by setting it to "" would be dropped and
				// silently no-op, and the controller does accept an empty value
				// for each of them (verified for gateway, which it stored as "").
				// ip, netmask and type keep omitempty: a static config_network is
				// rejected without them, and the provider never builds the object
				// with one missing. These names occur only in DeviceConfigNetwork
				// within Device, so matching the short name reaches nothing else.
				case "BondingEnabled", "DNS1", "DNS2", "DNSsuffix", "Gateway":
					f.OmitEmpty = false
				}

				return nil
			}
		case "Network":
			resource.FieldProcessor = func(name string, f *FieldInfo) error {
				switch name {
				case "InternetAccessEnabled", "IntraNetworkAccessEnabled":
					if f.FieldType == fields.Bool {
						f.CustomUnmarshalType = "*bool"
						f.CustomUnmarshalFunc = "emptyBoolToTrue"
					}
				case "DHCPDEnabled":
					// Some controllers (UniFi Network 10.x) return "true"/"false"
					// as JSON strings for this flag, which breaks a plain bool.
					// Decode through the tolerant types.Bool. See
					// terraform-provider-unifi #65.
					if f.FieldType == fields.Bool {
						f.CustomUnmarshalType = "*types.Bool"
						f.CustomUnmarshalFunc = "boolValue"
					}
				case "IPSecEspLifetime", "IPSecIkeLifetime":
					f.FieldType = fields.Int
					f.IsPointer = true
				case "WANDNS1", "WANDNS2", "WANIPV6DNS1", "WANIPV6DNS2", "DHCPDStart", "DHCPDStop", "DHCPDUnifiController",
					"DHCPDTFTPServer", "DHCPDWins1", "DHCPDWins2", "DHCPDWPAdUrl", "DomainName", "DHCPDGateway", "DHCPDNtp1", "DHCPDNtp2":
					f.OmitEmpty = true
					f.IsPointer = true
				case "DHCPDDNS1", "DHCPDDNS2", "DHCPDDNS3", "DHCPDDNS4":
					// The 10.x spec dropped the IPv4 regex on dhcpd_dns_1/2
					// but kept it on 3/4, which would leave the four slots
					// with mixed shapes. Pin all four to the tri-state
					// pointer contract used by the NTP/WINS/WAN DNS slots:
					// nil = omit (preserve the controller value), pointer to
					// "" = clear the slot, pointer to value = set it. A plain
					// always-serialized string would put "" on the wire for
					// every write that did not populate the slot, silently
					// clearing DNS configured out of band.
					f.OmitEmpty = true
					f.IsPointer = true
				case "WANDNS3", "WANDNS4":
					// The third and fourth WAN DNS servers. The spec still
					// carries the IPv4 regex on all four slots, so only 1/2
					// were pinned above. Give 3/4 the same tri-state pointer
					// contract: nil omits the key so a write that does not
					// manage them keeps the controller's servers, a pointer
					// sets the slot and a pointer to "" clears it.
					f.OmitEmpty = true
					f.IsPointer = true
				case "WANUsername", "WANPassword":
					// PPPoE credentials. Same tri-state contract as the DNS
					// slots: nil omits the key so an update that does not
					// manage them preserves the ISP login, a pointer sets it.
					// A plain always-serialized string would put "" on the
					// wire and clear the credentials, dropping the uplink.
					f.OmitEmpty = true
					f.IsPointer = true
				case "AutoScaleEnabled", "LteLanEnabled":
					// The controller stores no default for these: a network
					// created without the key simply does not have it, while a
					// network that was written once carries an explicit
					// true/false (verified on Network 10.6.106 - a freshly
					// created network has neither key, every pre-existing one
					// has both). A plain always-serialized bool therefore puts
					// false on the wire for every write that did not set them,
					// turning auto-scaling and LTE-LAN off - or, with a
					// provider-side default, on - behind the operator's back.
					// Use the same tri-state pointer contract as the DNS slots
					// above: nil = omit and preserve, pointer = set explicitly.
					f.OmitEmpty = true
					f.IsPointer = true
				case "VPNClientConfigurationRemoteIPOverrideEnabled":
					// A VPN server's "Alternate Address for Clients": the
					// address UniFi writes into the client configurations it
					// generates, in place of the WAN IP. Same tri-state
					// contract: nil = omit and preserve, so a client that does
					// not manage the override leaves one set in the UI alone.
					f.OmitEmpty = true
					f.IsPointer = true
				case "Enabled":
					// The default LAN is stored without an enabled key, and the
					// controller treats it as enabled. A plain bool reads that
					// absent key as false. As a *bool, nil means absent and an
					// update that leaves it nil does not send the key.
					f.OmitEmpty = true
					f.IsPointer = true
				case "Purpose":
					f.OmitEmpty = false
					f.IsPointer = false
				}
				if f.OmitEmpty && !f.IsArray {
					switch f.FieldType {
					case fields.Bool, fields.String:
						f.IsPointer = true
					}
				}
				return nil
			}
		case "SettingGlobalAp":
			resource.FieldProcessor = func(name string, f *FieldInfo) error {
				if strings.HasPrefix(name, "6E") {
					f.FieldName = strings.Replace(f.FieldName, "6E", "SixE", 1)
				}

				return nil
			}
		case "SettingGuestAccess":
			// The controller stores expire as a number of minutes (UniFi
			// Network 10.6.109) or the string "custom"; the type takes both.
			resource.FieldProcessor = func(name string, f *FieldInfo) error {
				if name == "Expire" {
					f.FieldType = fields.NumberOrString
				}
				return nil
			}
		case "SettingMgmt":
			// UniFi Network 11.0.104 sends an SSH key's date as a number; the
			// type takes a string as well.
			sshKeyField := NewFieldInfo(resource.StructName+"SSHKeys", "x_ssh_keys", "struct", "", false, false, false, "")
			sshKeyField.Fields = map[string]*FieldInfo{
				"name":        NewFieldInfo("Name", "name", fields.String, "", false, false, false, ""),
				"keyType":     NewFieldInfo("KeyType", "type", fields.String, "", false, false, false, ""),
				"key":         NewFieldInfo("Key", "key", fields.String, "", false, false, false, ""),
				"comment":     NewFieldInfo("Comment", "comment", fields.String, "", false, false, false, ""),
				"date":        NewFieldInfo("Date", "date", fields.NumberOrString, "", false, false, false, ""),
				"fingerprint": NewFieldInfo("Fingerprint", "fingerprint", fields.String, "", false, false, false, ""),
			}
			resource.Types[sshKeyField.FieldName] = sshKeyField

			resource.FieldProcessor = func(name string, f *FieldInfo) error {
				if name == "SSHKeys" {
					f.FieldType = sshKeyField.FieldName
				}
				return nil
			}
		case "SettingUsg":
			resource.FieldProcessor = func(name string, f *FieldInfo) error {
				if strings.HasSuffix(name, "Timeout") && name != "ArpCacheTimeout" {
					f.FieldType = fields.Int
					f.CustomUnmarshalType = fields.Number
				}
				return nil
			}
		case "Nat":
			resource.FieldProcessor = func(name string, f *FieldInfo) error {
				switch name {
				case "SourceFilter":
					f.IsPointer = true
				case "DestinationFilter":
					f.IsPointer = true
				// The translated port and the filter ports are strings on
				// the wire and may hold a range ("8080-8090"), which an
				// *int64 cannot decode. Decode either wire form through
				// types.Number.
				case "Port":
					f.FieldType = fields.String
					f.IsPointer = false
					f.OmitEmpty = true
					f.FieldValidation = ""
					f.CustomUnmarshalType = fields.Number
					f.CustomUnmarshalFunc = ""
				}
				return nil
			}
		case "Client":
			resource.FieldProcessor = func(name string, f *FieldInfo) error {
				switch name {
				case "Blocked":
					f.FieldType = fields.Bool
					f.IsPointer = true
					// Some controllers return "true"/"false" as JSON strings
					// for this flag, which breaks a plain *bool. Decode through
					// the tolerant types.Bool. See terraform-provider-unifi #132.
					f.CustomUnmarshalType = "*types.Bool"
					f.CustomUnmarshalFunc = "boolPtrValue"
				case "VirtualNetworkOverrideEnabled":
					f.FieldType = fields.Bool
					f.IsPointer = true
					f.OmitEmpty = true
				case "LastSeen":
					f.FieldType = fields.Int
					f.IsPointer = true
				}
				return nil
			}
		case "WLAN":
			resource.FieldProcessor = func(name string, f *FieldInfo) error {
				switch name {
				case "ScheduleWithDuration":
					// always send schedule, so we can empty it if we want to
					f.OmitEmpty = false
				}
				return nil
			}
		case "DNSRecord":
			resource.FieldProcessor = func(name string, f *FieldInfo) error {
				switch name {
				case "Hidden", "NoDelete", "NoEdit", "Enabled":
					f.FieldType = fields.Bool
				case "Priority", "Ttl", "Weight":
					f.FieldType = fields.Int
					f.CustomUnmarshalType = fields.Number
				}
				return nil
			}
		}

		err = resource.processJSON(b)
		if err != nil {
			fmt.Printf("skipping file %s: %s", fieldsFile.Name(), err)
			continue
		}

		// Add fields not present in the JAR schema to nested types.
		if resource.StructName == "Device" {
			if portOverrides, ok := resource.Types["DevicePortOverrides"]; ok {
				portOverrides.Fields["TaggedNetworkIDs"] = NewFieldInfo("TaggedNetworkIDs", "tagged_networkconf_ids", fields.String, "", true, true, false, "")
				// Network 10.6.109 renamed ld_mode to ld_status in the field spec;
				// retain ld_mode for pre-10.6.109 controllers. A pointer like its
				// siblings so a nil value is never written.
				portOverrides.Fields["LdMode"] = NewFieldInfo("LdMode", "ld_mode", fields.Bool, "", true, false, true, "")
				// lag_idx is the number of a link aggregation group, on its lead
				// port (op_mode "aggregate"). The field spec does not list it, but
				// the controller returns it in port_overrides, and an update sends
				// that array back as a whole. The pattern is not from the spec
				// either: it only states that groups count from 1, so that an empty
				// value decodes to nil and not to a group 0.
				portOverrides.Fields["LagIDX"] = NewFieldInfo("LagIDX", "lag_idx", fields.Int, "[1-9][0-9]*|^$", true, false, true, fields.Number)
			}
		}

		// Add resource to specification generator
		specGen.AddResource(resource)

		var code string
		if code, err = resource.generateCode(false); err != nil {
			panic(err)
		}

		// Determine output directory based on whether it's a setting
		var targetDir string
		if resource.IsSetting() {
			targetDir = filepath.Join(outDir, "settings")
			// Ensure settings directory exists
			if err := os.MkdirAll(targetDir, 0o755); err != nil {
				panic(err)
			}
		} else {
			targetDir = outDir
		}

		_ = os.Remove(filepath.Join(targetDir, goFile))
		if err := os.WriteFile(filepath.Join(targetDir, goFile), ([]byte)(code), 0o644); err != nil {
			panic(err)
		}

		if !resource.IsSetting() {
			implFile := strcase.ToSnake(structName) + ".go"
			implFilePath := filepath.Join(targetDir, implFile)

			if _, err := os.Stat(implFilePath); err != nil {
				if errors.Is(err, os.ErrNotExist) {
					var implCode string
					if implCode, err = resource.generateCode(true); err != nil {
						panic(err)
					}

					if err := os.WriteFile(filepath.Join(implFilePath), ([]byte)(implCode), 0o644); err != nil {
						panic(err)
					}
				}
			}
		}
	}

	// Write version file.
	versionGo := fmt.Appendf(nil, `
// Generated code. DO NOT EDIT.

package unifi

const UnifiVersion = %q
`, unifiVersion)

	versionGo, err = format.Source(versionGo)
	if err != nil {
		panic(err)
	}

	if err := os.WriteFile(filepath.Join(outDir, "version.generated.go"), versionGo, 0o644); err != nil {
		panic(err)
	}

	// Generate Terraform provider specification if requested
	if *generateSpec {
		specOutputFile := *specOutputPath
		if !filepath.IsAbs(specOutputFile) {
			specOutputFile = filepath.Join(wd, specOutputFile)
		}
		if err := specGen.WriteSpecification(specOutputFile); err != nil {
			panic(err)
		}
		fmt.Printf("Generated specification: %s\n", specOutputFile)
	}

	fmt.Printf("%s\n", outDir)
}

func (r *ResourceInfo) IsSetting() bool {
	return strings.HasPrefix(r.StructName, "Setting")
}

func (r *ResourceInfo) IsDevice() bool {
	return r.StructName == "Device"
}

func (r *ResourceInfo) IsV2() bool {
	return slices.Contains([]string{
		"ApGroup",
		"BGPConfig",
		"ContentFiltering",
		"DNSRecord",
		"FirewallPolicy",
		"FirewallZone",
		"Nat",
		"OSPFRouter",
		"QOSRule",
		"TrafficRoute",
	}, r.StructName)
}

func (r *ResourceInfo) CleanStructName() string {
	if r.IsSetting() {
		return strings.TrimPrefix(r.StructName, "Setting")
	}
	return r.StructName
}

func (r *ResourceInfo) processFields(fields map[string]any) {
	t := r.Types[r.StructName]
	for name, validation := range fields {
		fieldInfo, err := r.fieldInfoFromValidation(name, validation)
		if err != nil {
			continue
		}

		t.Fields[fieldInfo.FieldName] = fieldInfo
	}
}

func (r *ResourceInfo) fieldInfoFromValidation(name string, validation any) (*FieldInfo, error) {
	fieldName := strcase.ToCamel(name)
	fieldName = cleanName(fieldName, fieldReps)

	empty := &FieldInfo{}
	var fieldInfo *FieldInfo

	switch validation := validation.(type) {
	case []any:
		if len(validation) == 0 {
			fieldInfo = NewFieldInfo(fieldName, name, fields.String, "", false, true, false, "")
			err := r.FieldProcessor(fieldName, fieldInfo)
			return fieldInfo, err
		}
		if len(validation) > 1 {
			return empty, fmt.Errorf("unknown validation %#v", validation)
		}

		fieldInfo, err := r.fieldInfoFromValidation(name, validation[0])
		if err != nil {
			return empty, err
		}

		fieldInfo.OmitEmpty = true
		fieldInfo.IsArray = true
		fieldInfo.IsPointer = false

		err = r.FieldProcessor(fieldName, fieldInfo)
		return fieldInfo, err

	case map[string]any:
		typeName := r.StructName + fieldName

		result := NewFieldInfo(fieldName, name, typeName, "", true, false, true, "")
		result.Fields = make(map[string]*FieldInfo)

		for name, fv := range validation {
			child, err := r.fieldInfoFromValidation(name, fv)
			if err != nil {
				return empty, err
			}

			result.Fields[child.FieldName] = child
		}

		err := r.FieldProcessor(fieldName, result)
		r.Types[typeName] = result
		return result, err

	case string:
		fieldValidation := validation
		normalized := normalizeValidation(validation)

		omitEmpty := false

		switch normalized {
		case "falsetrue", "truefalse":
			fieldInfo = NewFieldInfo(fieldName, name, fields.Bool, "", omitEmpty, false, false, "")
			return fieldInfo, r.FieldProcessor(fieldName, fieldInfo)
		default:
			if _, err := strconv.ParseFloat(normalized, 64); err == nil {
				if normalized == "09" || normalized == "09.09" {
					fieldValidation = ""
				}

				if strings.Contains(normalized, ".") {
					if strings.Contains(validation, "\\.){3}") {
						break
					}

					omitEmpty = true
					fieldInfo = NewFieldInfo(fieldName, name, "float64", fieldValidation, omitEmpty, false, false, "")
					return fieldInfo, r.FieldProcessor(fieldName, fieldInfo)
				}

				omitEmpty = true
				fieldInfo = NewFieldInfo(fieldName, name, fields.Int, fieldValidation, omitEmpty, false, true, fields.Number)
				return fieldInfo, r.FieldProcessor(fieldName, fieldInfo)
			}
		}
		if validation != "" && normalized != "" {
			fmt.Printf("normalize %q to %q\n", validation, normalized)
		}

		omitEmpty = omitEmpty || (!strings.Contains(validation, "^$") && !strings.HasSuffix(fieldName, "Id"))
		fieldInfo = NewFieldInfo(fieldName, name, fields.String, fieldValidation, omitEmpty, false, false, "")
		return fieldInfo, r.FieldProcessor(fieldName, fieldInfo)
	}

	return empty, fmt.Errorf("unable to determine type from validation %q", validation)
}

func (r *ResourceInfo) processJSON(b []byte) error {
	var fields map[string]any
	err := json.Unmarshal(b, &fields)
	if err != nil {
		return err
	}

	r.processFields(fields)

	return nil
}

//go:embed api.go.tmpl
var apiGoTemplate string

//go:embed client.go.tmpl
var clientGoTemplate string

func (r *ResourceInfo) generateCode(isImpl bool) (string, error) {
	var err error
	var buf bytes.Buffer
	writer := io.Writer(&buf)

	var tpl *template.Template
	funcMap := template.FuncMap{
		"trimPrefix": strings.TrimPrefix,
	}

	if isImpl {
		tpl = template.Must(template.New("client.go.tmpl").Funcs(funcMap).Parse(clientGoTemplate))
	} else {
		tpl = template.Must(template.New("api.go.tmpl").Funcs(funcMap).Parse(apiGoTemplate))
	}

	err = tpl.Execute(writer, r)
	if err != nil {
		return "", fmt.Errorf("failed to render template: %w", err)
	}

	src, err := format.Source(buf.Bytes())
	if err != nil {
		return "", fmt.Errorf("failed to format source: %w", err)
	}

	return string(src), err
}

func normalizeValidation(re string) string {
	re = strings.ReplaceAll(re, "\\d", "[0-9]")
	re = strings.ReplaceAll(re, "[-+]?", "")
	re = strings.ReplaceAll(re, "[+-]?", "")
	re = strings.ReplaceAll(re, "[-]?", "")
	re = strings.ReplaceAll(re, "\\.", ".")
	re = strings.ReplaceAll(re, "[.]?", ".")

	quants := regexp.MustCompile(`\{\d*,?\d*\}|\*|\+|\?`)
	re = quants.ReplaceAllString(re, "")

	control := regexp.MustCompile(`[\(\[\]\)\|\-\$\^]`)
	re = control.ReplaceAllString(re, "")

	re = strings.TrimPrefix(re, "^")
	re = strings.TrimSuffix(re, "$")

	return re
}
