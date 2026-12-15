package testing

import (
	"net/http"
	"testing"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/vpc/v3/addressgroup"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
	"github.com/opentelekomcloud/gophertelekomcloud/testhelper/client"
)

func TestForceDelete(t *testing.T) {
	for _, status := range []int{http.StatusNoContent, http.StatusNotFound, http.StatusOK} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			th.SetupHTTP()
			defer th.TeardownHTTP()
			th.Mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				th.TestMethod(t, r, "DELETE")
				th.CheckEquals(t, "/address-groups/group-1/force", r.URL.RequestURI())
				th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
				th.TestBody(t, r, "")
				w.WriteHeader(status)
			})

			err := addressgroup.ForceDelete(client.ServiceClient(), "group-1")
			switch status {
			case http.StatusNoContent:
				th.AssertNoErr(t, err)
			case http.StatusNotFound:
				if _, ok := err.(golangsdk.ErrDefault404); !ok {
					t.Fatalf("expected ErrDefault404, got %v", err)
				}
			case http.StatusOK:
				if err == nil {
					t.Fatal("unexpected success for HTTP 200")
				}
			}
		})
	}
}
