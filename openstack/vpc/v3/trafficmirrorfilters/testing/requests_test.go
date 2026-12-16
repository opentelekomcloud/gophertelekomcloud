package testing

import (
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/opentelekomcloud/gophertelekomcloud/openstack/vpc/v3/trafficmirrorfilters"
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
		if response != "" {
			_, _ = io.WriteString(w, response)
		}
	})
}

func TestCreate(t *testing.T) {
	mock(t, "POST", "/traffic-mirror-filters", `{"traffic_mirror_filter":{"name":"test1","description":""}}`, 201,
		`{"request_id":"req","traffic_mirror_filter":{"id":"a","name":"test1","project_id":"p","type":"eni","ingress_rules":[],"egress_rules":[]}}`)
	empty := ""
	got, err := trafficmirrorfilters.Create(client.ServiceClient(), trafficmirrorfilters.CreateOpts{Name: "test1", Description: &empty})
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, &trafficmirrorfilters.Response{RequestID: "req", TrafficMirrorFilter: trafficmirrorfilters.TrafficMirrorFilter{
		ID: "a", Name: "test1", ProjectID: "p", Type: "eni", IngressRules: []trafficmirrorfilters.TrafficMirrorFilterRule{}, EgressRules: []trafficmirrorfilters.TrafficMirrorFilterRule{},
	}}, got)
}

func TestCreateErrors(t *testing.T) {
	mock(t, "POST", "/traffic-mirror-filters", `{"traffic_mirror_filter":{"name":"test1"}}`, 400, `{"error_msg":"bad request"}`)
	if _, err := trafficmirrorfilters.Create(client.ServiceClient(), trafficmirrorfilters.CreateOpts{}); err == nil {
		t.Fatal("expected missing name error")
	}
	if _, err := trafficmirrorfilters.Create(client.ServiceClient(), trafficmirrorfilters.CreateOpts{Name: "test1"}); err == nil {
		t.Fatal("expected create error")
	}
}

func TestGet(t *testing.T) {
	mock(t, "GET", "/traffic-mirror-filters/a", "", 200, `{
		"request_id":"req","traffic_mirror_filter":{"id":"a","name":"test1","created_at":"2022-08-29T06:22:01.000+00:00",
		"ingress_rules":[{"id":"rule","traffic_mirror_filter_id":"a","ethertype":"IPv6","protocol":"tcp",
		"source_cidr_block":"::/0","destination_cidr_block":"2002:50::44/128","source_port_range":"1-65535"}]}}`)
	got, err := trafficmirrorfilters.Get(client.ServiceClient(), "a")
	th.AssertNoErr(t, err)
	source := "1-65535"
	th.CheckDeepEquals(t, &trafficmirrorfilters.Response{RequestID: "req", TrafficMirrorFilter: trafficmirrorfilters.TrafficMirrorFilter{
		ID: "a", Name: "test1", CreatedAt: "2022-08-29T06:22:01.000+00:00",
		IngressRules: []trafficmirrorfilters.TrafficMirrorFilterRule{{
			ID: "rule", TrafficMirrorFilterID: "a", EtherType: "IPv6", Protocol: "tcp",
			SourceCIDRBlock: "::/0", DestinationCIDRBlock: "2002:50::44/128", SourcePortRange: &source,
		}},
	}}, got)
}

func TestGetNotFound(t *testing.T) {
	mock(t, "GET", "/traffic-mirror-filters/missing", "", 404, `{"error_msg":"not found"}`)
	if _, err := trafficmirrorfilters.Get(client.ServiceClient(), "missing"); err == nil {
		t.Fatal("expected get error")
	}
}

func TestUpdate(t *testing.T) {
	mock(t, "PUT", "/traffic-mirror-filters/a", `{"traffic_mirror_filter":{"name":"new","description":""}}`, 200,
		`{"request_id":"req","traffic_mirror_filter":{"id":"a","name":"new","description":"","updated_at":"2022-08-29T06:25:01Z"}}`)
	empty := ""
	got, err := trafficmirrorfilters.Update(client.ServiceClient(), "a", trafficmirrorfilters.UpdateOpts{Name: "new", Description: &empty})
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, &trafficmirrorfilters.Response{RequestID: "req", TrafficMirrorFilter: trafficmirrorfilters.TrafficMirrorFilter{
		ID: "a", Name: "new", UpdatedAt: "2022-08-29T06:25:01Z",
	}}, got)
}

func TestUpdateError(t *testing.T) {
	mock(t, "PUT", "/traffic-mirror-filters/missing", `{"traffic_mirror_filter":{"name":"new"}}`, 404, `{"error_msg":"not found"}`)
	if _, err := trafficmirrorfilters.Update(client.ServiceClient(), "missing", trafficmirrorfilters.UpdateOpts{Name: "new"}); err == nil {
		t.Fatal("expected update error")
	}
}

func TestDelete(t *testing.T) {
	mock(t, "DELETE", "/traffic-mirror-filters/a", "", 204, "")
	th.AssertNoErr(t, trafficmirrorfilters.Delete(client.ServiceClient(), "a"))
}

func TestDeleteError(t *testing.T) {
	mock(t, "DELETE", "/traffic-mirror-filters/missing", "", 404, `{"error_msg":"not found"}`)
	if err := trafficmirrorfilters.Delete(client.ServiceClient(), "missing"); err == nil {
		t.Fatal("expected delete error")
	}
}

func TestList(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()
	th.Mux.HandleFunc("/traffic-mirror-filters", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		marker := r.URL.Query().Get("marker")
		th.CheckDeepEquals(t, url.Values{
			"id": {"a", "b"}, "name": {"first", "second"}, "description": {"a & b", "other"}, "limit": {"1"}, "marker": {marker},
		}, r.URL.Query())
		w.Header().Set("Content-Type", "application/json")
		switch marker {
		case "start":
			_, _ = io.WriteString(w, `{"traffic_mirror_filters":[{"id":"a","type":"eni","egress_rules":[{
				"direction":"egress","priority":8,"source_port_range":null,"destination_port_range":"443-443"
			}]}],"page_info":{"current_count":1,"next_marker":"a"}}`)
		case "a":
			_, _ = io.WriteString(w, `{"traffic_mirror_filters":[{"id":"b","ingress_rules":[{"action":"accept"}]}],"page_info":{"current_count":1}}`)
		default:
			t.Errorf("unexpected marker %q", marker)
			w.WriteHeader(400)
		}
	})
	limit := 1
	got, err := trafficmirrorfilters.List(client.ServiceClient(), trafficmirrorfilters.ListOpts{
		ID: []string{"a", "b"}, Name: []string{"first", "second"}, Description: []string{"a & b", "other"}, Limit: &limit, Marker: "start",
	})
	th.AssertNoErr(t, err)
	port := "443-443"
	th.CheckDeepEquals(t, []trafficmirrorfilters.TrafficMirrorFilter{
		{ID: "a", Type: "eni", EgressRules: []trafficmirrorfilters.TrafficMirrorFilterRule{{Direction: "egress", Priority: 8, DestinationPortRange: &port}}},
		{ID: "b", IngressRules: []trafficmirrorfilters.TrafficMirrorFilterRule{{Action: "accept"}}},
	}, got)
}

func TestListEmpty(t *testing.T) {
	mock(t, "GET", "/traffic-mirror-filters?limit=0", "", 200, `{"traffic_mirror_filters":[],"page_info":{"current_count":0}}`)
	zero := 0
	got, err := trafficmirrorfilters.List(client.ServiceClient(), trafficmirrorfilters.ListOpts{Limit: &zero})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 0, len(got))
}

func TestListError(t *testing.T) {
	mock(t, "GET", "/traffic-mirror-filters", "", 400, `{"error_msg":"bad query"}`)
	if _, err := trafficmirrorfilters.List(client.ServiceClient(), trafficmirrorfilters.ListOpts{}); err == nil {
		t.Fatal("expected list error")
	}
}
