package recyclebin_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/opentelekomcloud/gophertelekomcloud/openstack/evs/v3/recyclebin"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
	"github.com/opentelekomcloud/gophertelekomcloud/testhelper/client"
)

func TestListPagination(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()
	calls := 0
	th.Mux.HandleFunc("/v3/project-id/recycle-bin-volumes/detail", func(w http.ResponseWriter, r *http.Request) {
		calls++
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		for key, value := range map[string]string{"name": "disk + name", "status": "restorable", "limit": "1", "availability_zone": "AZ2", "service_type": "EVS"} {
			th.AssertEquals(t, value, r.URL.Query().Get(key))
		}
		switch r.URL.Query().Get("offset") {
		case "1":
			_, err := fmt.Fprint(w, `{"count":3,"volumes":[{"id":"volume1","name":"first","status":"restorable","multiattach":false,"size":10,"metadata":{},"bootable":"false","tags":{},"volume_image_metadata":{},"pre_deleted_at":"2019-01-15T01:54:30.255000"}]}`)
			if err != nil {
				return
			}
		case "2":
			_, err := fmt.Fprint(w, `{"count":3,"volumes":[{"id":"volume2","multiattach":"false","volume_image_metadata":""}]}`)
			if err != nil {
				return
			}
		default:
			t.Errorf("unexpected offset %q", r.URL.Query().Get("offset"))
			w.WriteHeader(400)
		}
	})
	c := client.ServiceClient()
	c.Endpoint += "v3/project-id/"
	res, err := recyclebin.List(c, recyclebin.ListOpts{Name: "disk + name", Status: "restorable", Limit: 1, AvailabilityZone: "AZ2", ServiceType: "EVS", Offset: 1})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 2, calls)
	th.AssertEquals(t, 2, len(res))
	th.AssertEquals(t, "volume1", res[0].ID)
	th.AssertEquals(t, "volume2", res[1].ID)
	th.AssertEquals(t, "2019-01-15T01:54:30.255000", res[0].PreDeletedAt)
	th.AssertEquals(t, `"false"`, string(res[1].Multiattach))
}

func TestListEmpty(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()
	calls := 0
	th.Mux.HandleFunc("/recycle-bin-volumes/detail", func(w http.ResponseWriter, r *http.Request) {
		calls++
		th.AssertEquals(t, "1000", r.URL.Query().Get("limit"))
		_, err := fmt.Fprint(w, `{"count":0,"volumes":[]}`)
		if err != nil {
			return
		}
	})
	res, err := recyclebin.List(client.ServiceClient(), recyclebin.ListOpts{})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 0, len(res))
	th.AssertEquals(t, 1, calls)
}

func TestListErrors(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
	}{
		{400, `{"error":{"code":"invalid","message":"bad request"}}`}, {200, `invalid`},
		{200, `{"count":1,"volumes":[{"size":"invalid"}]}`}, {200, `{"count":"invalid","volumes":[{"id":"volume"}]}`},
	} {
		t.Run(fmt.Sprint(tc.status, tc.body), func(t *testing.T) {
			th.SetupHTTP()
			defer th.TeardownHTTP()
			th.Mux.HandleFunc("/recycle-bin-volumes/detail", func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, err := fmt.Fprint(w, tc.body)
				if err != nil {
					return
				}
			})
			if _, err := recyclebin.List(client.ServiceClient(), recyclebin.ListOpts{}); err == nil {
				t.Fatal("expected response error")
			}
		})
	}
}

func TestListSecondPageError(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()
	th.Mux.HandleFunc("/recycle-bin-volumes/detail", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("offset") == "1" {
			w.WriteHeader(400)
			return
		}
		_, err := fmt.Fprint(w, `{"count":2,"volumes":[{"id":"volume"}]}`)
		if err != nil {
			return
		}
	})
	res, err := recyclebin.List(client.ServiceClient(), recyclebin.ListOpts{Limit: 1})
	if err == nil || res != nil {
		t.Fatal("expected error without partial success")
	}
}
