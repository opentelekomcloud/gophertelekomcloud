package recyclebin_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/opentelekomcloud/gophertelekomcloud/openstack/common/pointerto"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/evs/v3/recyclebin"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
	"github.com/opentelekomcloud/gophertelekomcloud/testhelper/client"
)

func TestUpdatePolicy(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts recyclebin.UpdatePolicyOpts
		body string
	}{
		{"disabled", recyclebin.UpdatePolicyOpts{Switch: pointerto.Bool(false), ThresholdTime: pointerto.Int(8), KeepTime: pointerto.Int(1)}, `{"switch":false,"threshold_time":8,"keep_time":1}`},
		{"enabled", recyclebin.UpdatePolicyOpts{Switch: pointerto.Bool(true)}, `{"switch":true}`},
		{"partial", recyclebin.UpdatePolicyOpts{ThresholdTime: pointerto.Int(8)}, `{"threshold_time":8}`},
		{"empty", recyclebin.UpdatePolicyOpts{}, `{}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th.SetupHTTP()
			defer th.TeardownHTTP()
			th.Mux.HandleFunc("/recycle-bin-volumes/policy", func(w http.ResponseWriter, r *http.Request) {
				th.TestMethod(t, r, "PUT")
				th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
				th.TestJSONRequest(t, r, tc.body)
				_, err := fmt.Fprint(w, `{"switch":false,"threshold_time":8,"keep_time":1}`)
				if err != nil {
					return
				}
			})
			res, err := recyclebin.UpdatePolicy(client.ServiceClient(), tc.opts)
			th.AssertNoErr(t, err)
			th.AssertDeepEquals(t, recyclebin.Policy{Switch: false, ThresholdTime: 8, KeepTime: 1}, *res)
		})
	}
}

func TestUpdatePolicyErrors(t *testing.T) {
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
			if _, err := recyclebin.UpdatePolicy(client.ServiceClient(), recyclebin.UpdatePolicyOpts{}); err == nil {
				t.Fatal("expected response error")
			}
		})
	}
}
