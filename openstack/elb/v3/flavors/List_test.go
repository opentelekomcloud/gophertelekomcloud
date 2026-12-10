package flavors_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/opentelekomcloud/gophertelekomcloud/openstack/common/pointerto"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/elb/v3/flavors"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
	fake "github.com/opentelekomcloud/gophertelekomcloud/testhelper/client"
)

func TestList(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()
	th.Mux.HandleFunc("/flavors", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		query := r.URL.Query()
		th.AssertDeepEquals(t, []string{"flavor-1", "flavor-2"}, query["id"])
		th.AssertDeepEquals(t, []string{"small", "large"}, query["name"])
		th.AssertDeepEquals(t, []string{"L7", "L4"}, query["type"])
		th.AssertEquals(t, "false", query.Get("shared"))
		w.Header().Set("Content-Type", "application/json")
		switch query.Get("marker") {
		case "":
			_, _ = fmt.Fprint(w, `{"flavors":[{"id":"flavor-1","name":"small","shared":false,
				"type":"L7","flavor_sold_out":false,"info":{"connection":10,"cps":20,
				"qps":30,"https_cps":40,"lcu":50,"bandwidth":60}}],
				"page_info":{"next_marker":"flavor-1","current_count":1}}`)
		case "flavor-1":
			_, _ = fmt.Fprint(w, `{"flavors":[{"id":"flavor-2","name":"large","shared":true,
				"type":"L4","flavor_sold_out":true}],"page_info":{"next_marker":"","current_count":1}}`)
		default:
			t.Errorf("unexpected pagination marker %q", query.Get("marker"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	actual, err := flavors.List(fake.ServiceClient(), flavors.ListOpts{
		ID: []string{"flavor-1", "flavor-2"}, Name: []string{"small", "large"},
		Type: []string{"L7", "L4"}, Shared: pointerto.Bool(false),
	})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 2, len(actual))
	th.AssertDeepEquals(t, flavors.Flavor{
		ID: "flavor-1", Name: "small", Type: "L7",
		Info: flavors.FlavorInfo{Connection: 10, Cps: 20, Qps: 30, HttpsCps: 40, Lcu: 50, Bandwidth: 60},
	}, actual[0])
	th.AssertEquals(t, "flavor-2", actual[1].ID)
	th.AssertEquals(t, true, actual[1].Shared)
	th.AssertEquals(t, true, actual[1].SoldOut)
}

func TestListEmptyAndErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
		fails  bool
	}{
		{name: "empty", status: http.StatusOK, body: `{"flavors":[],"page_info":{}}`},
		{name: "API error", status: http.StatusForbidden, body: `{"error_msg":"forbidden"}`, fails: true},
		{name: "decode error", status: http.StatusOK, body: `{"flavors":`, fails: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th.SetupHTTP()
			defer th.TeardownHTTP()
			th.Mux.HandleFunc("/flavors", func(w http.ResponseWriter, r *http.Request) {
				th.TestMethod(t, r, "GET")
				th.AssertEquals(t, "L7", r.URL.Query().Get("type"))
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = fmt.Fprint(w, tc.body)
			})
			result, err := flavors.List(fake.ServiceClient(), flavors.ListOpts{Type: []string{"L7"}})
			if tc.fails {
				if err == nil {
					t.Fatal("expected API or response decoding error")
				}
			} else {
				th.AssertNoErr(t, err)
				th.AssertEquals(t, 0, len(result))
			}
		})
	}
}
