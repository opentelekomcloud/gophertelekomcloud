package testing

import (
	"io"
	"net/http"
	"net/url"
	"testing"

	sni "github.com/opentelekomcloud/gophertelekomcloud/openstack/vpc/v3/subnetworkinterfaces"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
	"github.com/opentelekomcloud/gophertelekomcloud/testhelper/client"
)

func mock(t *testing.T, method, path, body string, status int, response string) {
	th.SetupHTTP()
	t.Cleanup(th.TeardownHTTP)
	th.Mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, method)
		th.CheckEquals(t, path, r.URL.RequestURI())
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		if body == "" {
			th.TestBody(t, r, "")
		} else {
			th.TestJSONRequest(t, r, body)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, response)
	})
}

func TestCreate(t *testing.T) {
	mock(t, "POST", "/sub-network-interfaces", `{"sub_network_interface":{
		"virsubnet_id":"net","parent_id":"port","vlan_id":"42","description":"test",
		"ipv6_enable":false,"private_ip_address":"192.168.0.5","security_groups":[],
		"project_id":"project","allowed_address_pairs":[{"ip_address":"192.168.0.7"}]}}`, 201,
		`{"request_id":"req","sub_network_interface":{"id":"nic","vlan_id":42,"security_enabled":true,
		"tags":[{"key":"key","value":""}],"allowed_address_pairs":[{"ip_address":"192.168.0.7","mac_address":"fa:16:3e:26:7e:59"}]}}`)
	enabled := false
	got, err := sni.Create(client.ServiceClient(), sni.CreateOpts{SubNetworkInterface: sni.CreateOptions{
		VirSubnetID: "net", ParentID: "port", VLANID: "42", Description: "test", IPv6Enable: &enabled,
		PrivateIPAddress: "192.168.0.5", SecurityGroups: &[]string{}, ProjectID: "project",
		AllowedAddressPairs: []sni.AllowedAddressPair{{IPAddress: "192.168.0.7"}},
	}})
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, &sni.Response{RequestID: "req", SubNetworkInterface: sni.SubNetworkInterface{
		ID: "nic", VLANID: 42, SecurityEnabled: true, Tags: []sni.Tag{{Key: "key"}},
		AllowedAddressPairs: []sni.AllowedAddressPair{{IPAddress: "192.168.0.7", MACAddress: "fa:16:3e:26:7e:59"}},
	}}, got)
}

func TestCreateDryRun(t *testing.T) {
	mock(t, "POST", "/sub-network-interfaces", `{"dry_run":true,"sub_network_interface":{"virsubnet_id":"net","parent_id":"port"}}`, 202, "")
	got, err := sni.Create(client.ServiceClient(), sni.CreateOpts{DryRun: true, SubNetworkInterface: sni.CreateOptions{VirSubnetID: "net", ParentID: "port"}})
	th.AssertNoErr(t, err)
	if got != nil {
		t.Fatal("dry run returned an interface")
	}
}

func TestBatchCreate(t *testing.T) {
	mock(t, "POST", "/sub-network-interfaces/batch-create", `{"count":2,"sub_network_interface":{
		"virsubnet_id":"net","parent_id":"port","security_groups":["sg"],"description":"batch",
		"ipv6_enable":false,"project_id":"p","allowed_address_pairs":[{"ip_address":"192.168.0.8"}]}}`,
		201, `{"request_id":"req","sub_network_interfaces":[{"id":"a","vlan_id":9},{"id":"b","vlan_id":10}]}`)
	enabled := false
	got, err := sni.BatchCreate(client.ServiceClient(), sni.BatchCreateOpts{Count: 2, SubNetworkInterface: sni.BatchCreateOptions{
		VirSubnetID: "net", ParentID: "port", Description: "batch", SecurityGroups: &[]string{"sg"},
		IPv6Enable: &enabled, ProjectID: "p", AllowedAddressPairs: []sni.AllowedAddressPair{{IPAddress: "192.168.0.8"}},
	}})
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, &sni.BatchCreateResponse{RequestID: "req", SubNetworkInterfaces: []sni.SubNetworkInterface{{ID: "a", VLANID: 9}, {ID: "b", VLANID: 10}}}, got)
}

func TestBatchCreateDryRun(t *testing.T) {
	mock(t, "POST", "/sub-network-interfaces/batch-create", `{"dry_run":true,"count":2,"sub_network_interface":{"virsubnet_id":"net","parent_id":"port"}}`, 202, "")
	opts := sni.BatchCreateOpts{DryRun: true, SubNetworkInterface: sni.BatchCreateOptions{VirSubnetID: "net", ParentID: "port"}}
	if _, err := sni.BatchCreate(client.ServiceClient(), opts); err == nil {
		t.Fatal("expected missing count error")
	}
	opts.Count = 2
	got, err := sni.BatchCreate(client.ServiceClient(), opts)
	th.AssertNoErr(t, err)
	if got != nil {
		t.Fatal("dry run returned interfaces")
	}
}

func TestList(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()
	th.Mux.HandleFunc("/sub-network-interfaces", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		marker := r.URL.Query().Get("marker")
		th.CheckDeepEquals(t, url.Values{
			"marker": {marker}, "limit": {"1"}, "id": {"a", "b"}, "description": {"a & b"}, "vpc_id": {"vpc"},
			"virsubnet_id": {"net"}, "parent_id": {"port"}, "private_ip_address": {"192.168.0.1"},
			"mac_address": {"fa:16:3e:26:7e:59"}, "enable_eip": {"false"}, "scope": {"center"},
			"security_groups": {"sg"}, "parent_device_id": {"ecs"}, "vlan_id": {"1", "2"},
			"state": {"NORMAL"}, "ipv6_ip_address": {"2001:db8::1"}, "instance_id": {"inst"}, "instance_type": {"ELB"},
		}, r.URL.Query())
		w.Header().Set("Content-Type", "application/json")
		switch marker {
		case "start":
			_, _ = io.WriteString(w, `{"sub_network_interfaces":[{"id":"a"}],"page_info":{"next_marker":"a","current_count":1}}`)
		case "a":
			_, _ = io.WriteString(w, `{"sub_network_interfaces":[{"id":"b","state":null}],"page_info":{"previous_marker":"b","current_count":1}}`)
		default:
			t.Errorf("unexpected marker %q", marker)
			w.WriteHeader(400)
		}
	})
	limit, enabled := 1, false
	got, err := sni.List(client.ServiceClient(), sni.ListOpts{
		Limit: &limit, Marker: "start", ID: []string{"a", "b"}, Description: []string{"a & b"}, VPCID: []string{"vpc"},
		VirSubnetID: []string{"net"}, ParentID: []string{"port"}, PrivateIPAddress: []string{"192.168.0.1"},
		MACAddress: []string{"fa:16:3e:26:7e:59"}, EnableEIP: &enabled, Scope: "center", SecurityGroups: []string{"sg"},
		ParentDeviceID: []string{"ecs"}, VLANID: []int{1, 2}, State: []string{"NORMAL"}, IPv6IPAddress: []string{"2001:db8::1"},
		InstanceID: []string{"inst"}, InstanceType: []string{"ELB"},
	})
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, []sni.SubNetworkInterface{{ID: "a"}, {ID: "b"}}, got)
}

func TestListEmpty(t *testing.T) {
	mock(t, "GET", "/sub-network-interfaces?limit=0", "", 200, `{"sub_network_interfaces":[],"page_info":{"current_count":0}}`)
	zero := 0
	got, err := sni.List(client.ServiceClient(), sni.ListOpts{Limit: &zero})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 0, len(got))
}

func TestListError(t *testing.T) {
	mock(t, "GET", "/sub-network-interfaces", "", 400, `{}`)
	if _, err := sni.List(client.ServiceClient(), sni.ListOpts{}); err == nil {
		t.Fatal("expected list error")
	}
}

func TestGet(t *testing.T) {
	mock(t, "GET", "/sub-network-interfaces/nic", "", 200, `{"request_id":"req","sub_network_interface":{
		"id":"nic","virsubnet_id":"net","private_ip_address":"192.168.0.2","ipv6_ip_address":"2001:db8::1",
		"mac_address":"fa:16:3e:26:7e:59","parent_device_id":"ecs","parent_id":"port","description":"test",
		"vpc_id":"vpc","vlan_id":10,"security_groups":["sg"],"project_id":"project","state":"NORMAL",
		"created_at":"2025-02-10T08:21:16Z","updated_at":"2025-02-10T08:36:45Z","scope":"center","security_enabled":false}}`)
	got, err := sni.Get(client.ServiceClient(), "nic")
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, &sni.Response{RequestID: "req", SubNetworkInterface: sni.SubNetworkInterface{
		ID: "nic", VirSubnetID: "net", PrivateIPAddress: "192.168.0.2", IPv6IPAddress: "2001:db8::1",
		MACAddress: "fa:16:3e:26:7e:59", ParentDeviceID: "ecs", ParentID: "port", Description: "test",
		VPCID: "vpc", VLANID: 10, SecurityGroups: []string{"sg"}, ProjectID: "project", State: "NORMAL",
		CreatedAt: "2025-02-10T08:21:16Z", UpdatedAt: "2025-02-10T08:36:45Z", Scope: "center",
	}}, got)
}

func TestGetError(t *testing.T) {
	mock(t, "GET", "/sub-network-interfaces/missing", "", 404, `{}`)
	if _, err := sni.Get(client.ServiceClient(), "missing"); err == nil {
		t.Fatal("expected not found error")
	}
}

func TestCount(t *testing.T) {
	mock(t, "GET", "/sub-network-interfaces/count", "", 200, `{"request_id":"req","sub_network_interfaces":2}`)
	got, err := sni.Count(client.ServiceClient())
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, &sni.CountResponse{RequestID: "req", SubNetworkInterfaces: 2}, got)
}

func TestCountZero(t *testing.T) {
	mock(t, "GET", "/sub-network-interfaces/count", "", 200, `{"request_id":"empty","sub_network_interfaces":0}`)
	got, err := sni.Count(client.ServiceClient())
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, &sni.CountResponse{RequestID: "empty"}, got)
}

func TestCountError(t *testing.T) {
	mock(t, "GET", "/sub-network-interfaces/count", "", 403, `{}`)
	if _, err := sni.Count(client.ServiceClient()); err == nil {
		t.Fatal("expected count error")
	}
}

func TestUpdate(t *testing.T) {
	mock(t, "PUT", "/sub-network-interfaces/nic", `{"sub_network_interface":{"description":"","security_groups":[],"allowed_address_pairs":[]}}`,
		200, `{"request_id":"req","sub_network_interface":{"id":"nic","state":null,"description":"","security_groups":[],"allowed_address_pairs":[]}}`)
	empty := ""
	got, err := sni.Update(client.ServiceClient(), "nic", sni.UpdateOpts{SubNetworkInterface: sni.UpdateOptions{
		Description: &empty, SecurityGroups: &[]string{}, AllowedAddressPairs: &[]sni.AllowedAddressPair{},
	}})
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, &sni.Response{RequestID: "req", SubNetworkInterface: sni.SubNetworkInterface{
		ID: "nic", SecurityGroups: []string{}, AllowedAddressPairs: []sni.AllowedAddressPair{},
	}}, got)
}

func TestUpdateDryRun(t *testing.T) {
	mock(t, "PUT", "/sub-network-interfaces/nic", `{"dry_run":true,"sub_network_interface":{"description":"new"}}`, 202, "")
	description := "new"
	got, err := sni.Update(client.ServiceClient(), "nic", sni.UpdateOpts{DryRun: true, SubNetworkInterface: sni.UpdateOptions{Description: &description}})
	th.AssertNoErr(t, err)
	if got != nil {
		t.Fatal("dry run returned an interface")
	}
}

func TestUpdateError(t *testing.T) {
	mock(t, "PUT", "/sub-network-interfaces/nic", `{"sub_network_interface":{"security_groups":["sg"]}}`, 404, `{}`)
	_, err := sni.Update(client.ServiceClient(), "nic", sni.UpdateOpts{SubNetworkInterface: sni.UpdateOptions{SecurityGroups: &[]string{"sg"}}})
	if err == nil {
		t.Fatal("expected update error")
	}
}

func TestDelete(t *testing.T) {
	mock(t, "DELETE", "/sub-network-interfaces/nic", "", 204, "")
	th.AssertNoErr(t, sni.Delete(client.ServiceClient(), "nic"))
}

func TestDeleteError(t *testing.T) {
	mock(t, "DELETE", "/sub-network-interfaces/missing", "", 404, `{}`)
	if err := sni.Delete(client.ServiceClient(), "missing"); err == nil {
		t.Fatal("expected delete error")
	}
}

func TestCreateError(t *testing.T) {
	mock(t, "POST", "/sub-network-interfaces", `{"sub_network_interface":{"virsubnet_id":"net","parent_id":"port"}}`, 400, `{}`)
	if _, err := sni.Create(client.ServiceClient(), sni.CreateOpts{SubNetworkInterface: sni.CreateOptions{VirSubnetID: "net", ParentID: "port"}}); err == nil {
		t.Fatal("expected create error")
	}
}
