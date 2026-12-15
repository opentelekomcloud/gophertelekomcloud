package testing

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/opentelekomcloud/gophertelekomcloud/openstack/cce/v3/clusters"
	fake "github.com/opentelekomcloud/gophertelekomcloud/openstack/cce/v3/common"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
)

func TestUpdateV3ClusterSecurityGroup(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc("/api/v3/projects/c59fd21fd2a94963b822d8985b884673/clusters/cluster-id", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "PUT")
		th.TestHeader(t, r, "X-Auth-Token", fake.TokenID)
		th.TestJSONRequest(t, r, `{"spec":{"hostNetwork":{"SecurityGroup":"security-group-id"}}}`)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"metadata":{"uid":"cluster-id"},"spec":{"hostNetwork":{"SecurityGroup":"security-group-id"}}}`)
	})

	actual, err := clusters.Update(fake.ServiceClient(), "cluster-id", clusters.UpdateOpts{
		Spec: clusters.UpdateSpec{
			HostNetwork: &clusters.UpdateHostNetworkSpec{SecurityGroupId: "security-group-id"},
		},
	})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, "cluster-id", actual.Metadata.Id)
	th.AssertEquals(t, "security-group-id", actual.Spec.HostNetwork.SecurityGroupId)
}

func TestUpdateV3ClusterSecurityGroupErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{name: "api error", status: http.StatusForbidden, body: `{"message":"forbidden"}`},
		{name: "invalid response", status: http.StatusOK, body: `{"spec":`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th.SetupHTTP()
			defer th.TeardownHTTP()
			th.Mux.HandleFunc("/api/v3/projects/c59fd21fd2a94963b822d8985b884673/clusters/cluster-id", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = fmt.Fprint(w, tc.body)
			})
			_, err := clusters.Update(fake.ServiceClient(), "cluster-id", clusters.UpdateOpts{
				Spec: clusters.UpdateSpec{
					HostNetwork: &clusters.UpdateHostNetworkSpec{SecurityGroupId: "security-group-id"},
				},
			})
			if err == nil {
				t.Fatal("expected update error")
			}
		})
	}
}
