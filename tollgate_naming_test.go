package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// WZ1.3 — router-side config objects and paths are tollgate-*, not
// net4sats-*. These tests pin the rename so a revert or partial
// reintroduction fails loudly. External contracts that legitimately keep
// the net4sats name (apk feed package `net4sats`, the configwiz release
// tarball asset name, upstream repo URLs in comments) are exempt — see
// TestDeploySourceTollgateNaming for the exact allowlist.

// TestDeploySourceTollgateNaming scans deploy.go for every router-side
// path/object the WZ1.3 rename covers: the wifi STA uci section, hostname
// prefix, DNS domains, NDS gateway branding, uhttpd section + docroots,
// the captive-portal site dir, and the wireless rollback snapshot.
func TestDeploySourceTollgateNaming(t *testing.T) {
	src, err := os.ReadFile("deploy.go")
	if err != nil {
		t.Fatalf("reading deploy.go: %v", err)
	}
	s := string(src)

	// Legacy cleanup only: these exact commands REMOVE pre-rename net4sats
	// state from routers deployed by older wizards (stale DNS records and
	// the old uhttpd.net4sats section, which would otherwise fight
	// uhttpd.tollgate for :8090). They are stripped before the banned scan
	// so reintroducing net4sats anywhere else still fails.
	for _, legacy := range []string{
		`/net4sats\\.lan/d; `, // hosts sed delete
		`/net4sats\\.local/d'`,
		"\"uci -q del_list dhcp.@dnsmasq[0].address='/net4sats.lan/\" + routerIP + \"' 2>/dev/null; true\",",
		"\"uci -q delete uhttpd.net4sats 2>/dev/null; true\",",
	} {
		s = strings.ReplaceAll(s, legacy, "")
	}

	banned := []string{
		"wireless.net4sats_uplink",   // uci iface section → wireless.tollgate_uplink
		"uhttpd.net4sats",            // uci uhttpd instance → uhttpd.tollgate
		"/www/net4sats",              // admin docroot (+ /www/net4sats-redirect) → /www/tollgate*
		"net4sats.lan",               // DNS domain → tollgate.lan only
		"net4sats.local",             // mDNS domain → tollgate.local only
		"net4sats-captive-portal",    // portal site dir → tollgate-captive-portal-site
		"wireless.pre-net4sats",      // rollback snapshot → wireless.pre-tollgate
		`nodeName := "net4sats-"`,    // hostname/SSID prefix → tollgate-
		"gatewaydomainname='net4sats", // NDS gateway domain → tollgate.lan
	}
	for _, b := range banned {
		if strings.Contains(s, b) {
			t.Errorf("deploy.go still contains %q (WZ1.3 rename to tollgate-*)", b)
		}
	}

	want := []string{
		"wireless.tollgate_uplink",
		"uhttpd.tollgate",
		"/www/tollgate",
		"/etc/tollgate/tollgate-captive-portal-site",
		`nodeName := "tollgate-"`,
		"gatewaydomainname='tollgate.lan'",
		"wireless.pre-tollgate",
	}
	for _, w := range want {
		if !strings.Contains(s, w) {
			t.Errorf("deploy.go missing %q", w)
		}
	}
}

// TestEmbeddedUhttpdTollgateSection pins the vendored uhttpd config
// shipped as uhttpd_tollgate: section name 'tollgate', docroot /www/tollgate.
func TestEmbeddedUhttpdTollgateSection(t *testing.T) {
	s := string(uhttpdTollgate)
	for _, want := range []string{
		"config uhttpd 'tollgate'",
		"option home '/www/tollgate'",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("uhttpd_tollgate missing %q", want)
		}
	}
	if strings.Contains(s, "net4sats") {
		t.Errorf("uhttpd_tollgate still contains 'net4sats':\n%s", s)
	}
}

// TestPWAAssetsTollgateBranding pins the PWA identity of both embedded
// web roots (admin + captive portal): manifest name/start_url and the
// service-worker cache scope move to /tollgate/.
func TestPWAAssetsTollgateBranding(t *testing.T) {
	for _, root := range []string{"admin", "portal"} {
		fsys := adminFS
		if root == "portal" {
			fsys = portalFS
		}
		manifest := readFromEmbedFS(fsys, root+"/manifest.json")
		if manifest == nil {
			t.Fatalf("embedded %s/manifest.json not found", root)
		}
		var m struct {
			Name      string `json:"name"`
			ShortName string `json:"short_name"`
			StartURL  string `json:"start_url"`
		}
		if err := json.Unmarshal(manifest, &m); err != nil {
			t.Fatalf("%s/manifest.json: %v", root, err)
		}
		if m.Name != "TollGate Admin" {
			t.Errorf("%s/manifest.json name = %q, want %q", root, m.Name, "TollGate Admin")
		}
		if m.StartURL != "/tollgate/" {
			t.Errorf("%s/manifest.json start_url = %q, want %q", root, m.StartURL, "/tollgate/")
		}
		if strings.Contains(string(manifest), "/net4sats/") {
			t.Errorf("%s/manifest.json still references /net4sats/ paths", root)
		}

		sw := readFromEmbedFS(fsys, root+"/sw.js")
		if sw == nil {
			t.Fatalf("embedded %s/sw.js not found", root)
		}
		if !strings.Contains(string(sw), "tollgate-v1") {
			t.Errorf("%s/sw.js missing tollgate-v1 cache name", root)
		}
		if strings.Contains(string(sw), "net4sats") {
			t.Errorf("%s/sw.js still references net4sats", root)
		}
	}

	// admin SPA registers the service worker under the renamed docroot.
	idx := readFromEmbedFS(adminFS, "admin/index.html")
	if idx == nil {
		t.Fatal("embedded admin/index.html not found")
	}
	if !strings.Contains(string(idx), "register('/tollgate/sw.js')") {
		t.Error(`admin/index.html must register the service worker at '/tollgate/sw.js'`)
	}
}
