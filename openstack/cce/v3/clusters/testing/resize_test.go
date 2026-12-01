package testing

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/opentelekomcloud/gophertelekomcloud/openstack/cce/v3/clusters"
	fake "github.com/opentelekomcloud/gophertelekomcloud/openstack/cce/v3/common"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
)

func TestResizeV3Cluster(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts clusters.ResizeOpts
		body string
	}{
		{
			name: "standard",
			opts: clusters.ResizeOpts{FlavorResize: "cce.s1.medium"},
			body: `{"flavorResize":"cce.s1.medium"}`,
		},
		{
			name: "dedicated hybrid",
			opts: clusters.ResizeOpts{
				FlavorResize: "cce.s2.large",
				ExtendParam:  &clusters.ResizeExtendParam{DecMasterFlavor: "master-flavor"},
			},
			body: `{"flavorResize":"cce.s2.large","extendParam":{"decMasterFlavor":"master-flavor"}}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th.SetupHTTP()
			defer th.TeardownHTTP()
			th.Mux.HandleFunc("/api/v3/projects/c59fd21fd2a94963b822d8985b884673/clusters/cluster-id/operation/resize", func(w http.ResponseWriter, r *http.Request) {
				th.TestMethod(t, r, "POST")
				th.TestHeader(t, r, "X-Auth-Token", fake.TokenID)
				th.TestHeader(t, r, "Content-Type", "application/json")
				th.TestJSONRequest(t, r, tc.body)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = fmt.Fprint(w, `{"jobID":"13b8d958-8fcf-11ed-aef3-0255ac1001bd"}`)
			})

			actual, err := clusters.Resize(fake.ServiceClient(), "cluster-id", tc.opts)
			th.AssertNoErr(t, err)
			th.AssertEquals(t, "13b8d958-8fcf-11ed-aef3-0255ac1001bd", actual.JobID)
		})
	}
}

func TestResizeV3ClusterErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		opts   clusters.ResizeOpts
		status int
		body   string
	}{
		{name: "missing flavor"},
		{
			name: "api error", opts: clusters.ResizeOpts{FlavorResize: "cce.s1.medium"},
			status: http.StatusBadRequest, body: `{"message":"invalid flavor"}`,
		},
		{
			name: "invalid response", opts: clusters.ResizeOpts{FlavorResize: "cce.s1.medium"},
			status: http.StatusCreated, body: `{"jobID":`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th.SetupHTTP()
			defer th.TeardownHTTP()
			called := false
			th.Mux.HandleFunc("/api/v3/projects/c59fd21fd2a94963b822d8985b884673/clusters/cluster-id/operation/resize", func(w http.ResponseWriter, r *http.Request) {
				called = true
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = fmt.Fprint(w, tc.body)
			})
			_, err := clusters.Resize(fake.ServiceClient(), "cluster-id", tc.opts)
			if err == nil {
				t.Fatal("expected resize error")
			}
			if tc.opts.FlavorResize == "" && called {
				t.Fatal("missing required flavor must fail before HTTP request")
			}
		})
	}
}
