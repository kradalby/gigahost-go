package tfprovider

import (
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// The live record lists the primary IPv6 entry first under the same ip_id as
// its IPv4 address; Read must refresh from the IPv4 entry or every apply
// leaves a diff.
func TestServerRDNSReadUsesIPv4Entry(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	h.api.Route(http.MethodGet, "/servers/18394").Respond(http.StatusOK, `{"meta":{"status":200},"data":[{
		"srv_id":"18394","ips":[
			{"ip_id":"7797","sub_id":"4038","ip_v4v6":"ipv6","ip_address":"2001:db8::236","ip_reverse":"","ip_reverse_v6":""},
			{"ip_id":"7797","sub_id":"4038","ip_v4v6":"ipv4","ip_address":"192.0.2.236","ip_reverse":"mail.example.no","ip_reverse_v6":""}
		]}]}`)

	objType := h.resourceObjectType("gigahost_server_rdns")
	got := h.read("gigahost_server_rdns", mkObject(objType, map[string]tftypes.Value{
		"id": tfStr("18394/7797"), "server_id": tfStr("18394"), "ip_id": tfStr("7797"), "dns": tfStr("mail.example.no"),
	}))

	if dns := str(got, "dns"); dns != "mail.example.no" {
		t.Fatalf("dns = %q, want the IPv4 entry's reverse", dns)
	}
}

// Live shape: an IPv6 address carries its own rDNS in ip_reverse_v6 under the
// ip_id it shares with its IPv4 sibling.
const rdnsIPv6ServerJSON = `{"meta":{"status":200},"data":[{
	"srv_id":"18394","ips":[
		{"ip_id":"7797","sub_id":"4038","ip_v4v6":"ipv6","ip_address":"2001:db8::236","ip_reverse":"","ip_reverse_v6":"v6.example.no"},
		{"ip_id":"7797","sub_id":"4038","ip_v4v6":"ipv4","ip_address":"192.0.2.236","ip_reverse":"v4.example.no","ip_reverse_v6":"v6.example.no"}
	]}]}`

func TestServerRDNSIPv6(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	objType := h.resourceObjectType("gigahost_server_rdns")

	h.api.Expect(http.MethodPut, "/servers/18394/reverse").
		WithJSON(`{"ip_id":"7797","v4v6":"ipv6","dns":"mail.example.no"}`)

	config := mkObject(objType, map[string]tftypes.Value{
		"server_id": tfStr("18394"), "ip_id": tfStr("7797"), "version": tfStr("ipv6"), "dns": tfStr("mail.example.no"),
	})
	planned := mkObject(objType, map[string]tftypes.Value{
		"id":        tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"server_id": tfStr("18394"), "ip_id": tfStr("7797"), "version": tfStr("ipv6"), "dns": tfStr("mail.example.no"),
	})

	res := h.apply("gigahost_server_rdns", nullObject(objType), planned, config)
	if res.HasError() {
		t.Fatalf("create: %s", res.ErrorText())
	}

	if id := str(res.State, "id"); id != "18394/7797/ipv6" {
		t.Errorf("id = %q, want 18394/7797/ipv6", id)
	}

	h.api.Route(http.MethodGet, "/servers/18394").Respond(http.StatusOK, rdnsIPv6ServerJSON)

	got := h.read("gigahost_server_rdns", res.stateValue)
	if dns := str(got, "dns"); dns != "v6.example.no" {
		t.Errorf("dns = %q, want the IPv6 entry's reverse", dns)
	}

	h.api.Expect(http.MethodPut, "/servers/18394/reverse").
		WithJSON(`{"ip_id":"7797","v4v6":"ipv6","dns":""}`)

	if res := h.apply("gigahost_server_rdns", res.stateValue, nullObject(objType), nullObject(objType)); res.HasError() {
		t.Fatalf("delete: %s", res.ErrorText())
	}

	imported := h.importState("gigahost_server_rdns", "18394/7797/ipv6")
	if len(imported) != 1 || str(imported[0], "version") != "ipv6" || str(imported[0], "ip_id") != "7797" {
		t.Errorf("import = %v, want ip_id 7797 version ipv6", imported)
	}
}

func TestServerRDNSVersionReplace(t *testing.T) {
	t.Parallel()

	h := newHarness(t)
	objType := h.resourceObjectType("gigahost_server_rdns")

	prior := mkObject(objType, map[string]tftypes.Value{
		"id": tfStr("18394/7797"), "server_id": tfStr("18394"), "ip_id": tfStr("7797"), "dns": tfStr("v4.example.no"),
	})

	for version, replace := range map[string]bool{"ipv4": false, "ipv6": true} {
		config := mkObject(objType, map[string]tftypes.Value{
			"server_id": tfStr("18394"), "ip_id": tfStr("7797"), "version": tfStr(version), "dns": tfStr("v4.example.no"),
		})

		res := h.plan("gigahost_server_rdns", prior, config)
		if res.HasError() {
			t.Fatalf("plan %s: %s", version, res.ErrorText())
		}

		if res.Replaces("version") != replace {
			t.Errorf("version unset to %s: replace = %v, want %v", version, !replace, replace)
		}
	}
}
