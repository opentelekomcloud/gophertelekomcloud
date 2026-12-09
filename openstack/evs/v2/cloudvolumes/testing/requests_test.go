package testing

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/opentelekomcloud/gophertelekomcloud/openstack/evs/v2/cloudvolumes"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
	"github.com/opentelekomcloud/gophertelekomcloud/testhelper/client"
)

func TestListEnterpriseProject(t *testing.T) {
	for _, projectID := range []string{"enterprise-project", "all_granted_eps"} {
		t.Run(projectID, func(t *testing.T) {
			th.SetupHTTP()
			defer th.TeardownHTTP()
			th.Mux.HandleFunc("/cloudvolumes/detail", func(w http.ResponseWriter, r *http.Request) {
				th.TestMethod(t, r, "GET")
				th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
				th.CheckDeepEquals(t, url.Values{
					"enterprise_project_id": {projectID},
					"name":                  {"disk & one"}, "status": {"available"}, "metadata": {`{"key":"value"}`},
					"id": {"disk-1"}, "ids": {`["disk-1","disk-2"]`}, "availability_zone": {"az-1"},
					"dedicated_storage_id": {"storage"}, "dedicated_storage_name": {"pool"},
					"multiattach": {"true"}, "service_type": {"EVS"}, "server_id": {"server"},
					"sort_key": {"created_at"}, "sort_dir": {"asc"}, "volume_type_id": {"type"},
					"limit": {"1"}, "offset": {"2"}, "marker": {"previous"},
				}, r.URL.Query())
				w.Header().Set("Content-Type", "application/json")
				_, _ = fmt.Fprint(w, `{"volumes":[{
					"id":"disk-1","name":"disk & one","status":"available",
					"enterprise_project_id":"enterprise-project","serial_number":"serial",
					"iops":{"frozened":false,"id":"iops-1","total_val":3000},
					"throughput":{"frozened":true,"id":"throughput-1","total_val":125},
					"metadata":{"__system__encrypted":"0","orderID":"order"},
					"dedicated_storage_id":"storage","dedicated_storage_name":"pool"
				}]}`)
			})
			volumes, err := cloudvolumes.List(client.ServiceClient(), cloudvolumes.ListOpts{
				EnterpriseProjectID: projectID, Name: "disk & one", Status: "available", Metadata: `{"key":"value"}`,
				ID: "disk-1", IDs: `["disk-1","disk-2"]`, AvailabilityZone: "az-1",
				DedicatedStorageID: "storage", DedicatedStorageName: "pool", Multiattach: true,
				ServiceType: "EVS", ServerID: "server", SortKey: "created_at", SortDir: "asc",
				VolumeTypeID: "type", Limit: 1, Offset: 2, Marker: "previous",
			})
			th.AssertNoErr(t, err)
			th.AssertEquals(t, 1, len(volumes))
			volume := volumes[0]
			th.AssertEquals(t, "enterprise-project", volume.EnterpriseProjectID)
			th.AssertEquals(t, "serial", volume.SerialNumber)
			th.CheckDeepEquals(t, &cloudvolumes.QoS{ID: "iops-1", TotalVal: 3000}, volume.IOPS)
			th.CheckDeepEquals(t, &cloudvolumes.QoS{Frozened: true, ID: "throughput-1", TotalVal: 125}, volume.Throughput)
			th.AssertEquals(t, "order", volume.Metadata.OrderID)
			th.AssertEquals(t, "storage", volume.DedicatedStorageID)
		})
	}
}

func TestListOptionalPerformance(t *testing.T) {
	for _, tt := range []struct {
		name    string
		body    string
		wantErr bool
	}{
		{name: "absent", body: `{"volumes":[{"id":"disk-1"}]}`},
		{name: "null", body: `{"volumes":[{"iops":null,"throughput":null}]}`},
		{name: "empty", body: `{"volumes":[]}`},
		{name: "invalid response", body: `{"volumes":[{"throughput":{"total_val":"invalid"}}]}`, wantErr: true},
		{name: "HTTP error", body: `{"error":{"code":"BadRequest","message":"invalid filter"}}`, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			th.SetupHTTP()
			defer th.TeardownHTTP()
			th.Mux.HandleFunc("/cloudvolumes/detail", func(w http.ResponseWriter, r *http.Request) {
				th.AssertEquals(t, "", r.URL.RawQuery)
				w.Header().Set("Content-Type", "application/json")
				if tt.name == "HTTP error" {
					w.WriteHeader(http.StatusBadRequest)
				}
				_, _ = fmt.Fprint(w, tt.body)
			})
			volumes, err := cloudvolumes.List(client.ServiceClient(), cloudvolumes.ListOpts{})
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected list error")
				}
				return
			}
			th.AssertNoErr(t, err)
			if tt.name == "empty" {
				th.AssertEquals(t, 0, len(volumes))
			} else {
				th.AssertEquals(t, 1, len(volumes))
				if volumes[0].IOPS != nil || volumes[0].Throughput != nil {
					t.Fatal("absent or null performance information should remain nil")
				}
			}
		})
	}
}
