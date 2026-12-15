package recyclebin_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/opentelekomcloud/gophertelekomcloud/openstack/evs/v3/recyclebin"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
	"github.com/opentelekomcloud/gophertelekomcloud/testhelper/client"
)

func TestGetPolicy(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		t.Run(fmt.Sprint(enabled), func(t *testing.T) {
			th.SetupHTTP()
			defer th.TeardownHTTP()
			th.Mux.HandleFunc("/v3/project-id/recycle-bin-volumes/policy", func(w http.ResponseWriter, r *http.Request) {
				th.TestMethod(t, r, "GET")
				th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
				_, err := fmt.Fprintf(w, `{"switch":%t,"threshold_time":7,"keep_time":8}`, enabled)
				if err != nil {
					return
				}
			})
			c := client.ServiceClient()
			c.Endpoint += "v3/project-id/"
			got, err := recyclebin.GetPolicy(c)
			th.AssertNoErr(t, err)
			th.AssertDeepEquals(t, recyclebin.Policy{Switch: enabled, ThresholdTime: 7, KeepTime: 8}, *got)
		})
	}
}

func TestGetPolicyErrors(t *testing.T) {
	for _, status := range []int{400, 200} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			th.SetupHTTP()
			defer th.TeardownHTTP()
			th.Mux.HandleFunc("/recycle-bin-volumes/policy", func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				_, err := fmt.Fprint(w, `invalid`)
				if err != nil {
					return
				}
			})
			if _, err := recyclebin.GetPolicy(client.ServiceClient()); err == nil {
				t.Fatal("expected response error")
			}
		})
	}
}
