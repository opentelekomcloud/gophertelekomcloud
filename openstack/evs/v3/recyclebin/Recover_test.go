package recyclebin_test

import (
	"io"
	"net/http"
	"testing"

	"github.com/opentelekomcloud/gophertelekomcloud/openstack/evs/v3/recyclebin"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
	"github.com/opentelekomcloud/gophertelekomcloud/testhelper/client"
)

func TestRecover(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()
	th.Mux.HandleFunc("/v3/project-id/recycle-bin-volumes/volume-id/revert", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "POST")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		b, err := io.ReadAll(r.Body)
		th.AssertNoErr(t, err)
		th.AssertEquals(t, "", string(b))
		w.WriteHeader(204)
	})
	c := client.ServiceClient()
	c.Endpoint += "v3/project-id/"
	th.AssertNoErr(t, recyclebin.Recover(c, "volume-id"))
}

func TestRecoverError(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()
	th.Mux.HandleFunc("/recycle-bin-volumes/volume-id/revert", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
	})
	if err := recyclebin.Recover(client.ServiceClient(), "volume-id"); err == nil {
		t.Fatal("expected HTTP error")
	}
}
