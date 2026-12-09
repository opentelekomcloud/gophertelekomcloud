package testing

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/opentelekomcloud/gophertelekomcloud/openstack/evs/v3/volumes"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
	"github.com/opentelekomcloud/gophertelekomcloud/testhelper/client"
)

func TestCreatePerformanceOptions(t *testing.T) {
	tests := []struct {
		name string
		opts volumes.CreateOpts
		body string
	}{
		{
			name: "GPSSD2",
			opts: volumes.CreateOpts{
				AvailabilityZone: "az-1", VolumeType: "GPSSD2", Size: 10,
				Name: "disk", Description: "description", Count: 1,
				BackupID: "backup", Shareable: "true", Multiattach: true,
				Metadata: map[string]string{"hw:passthrough": "true"},
				Tags:     map[string]string{"key": "value"}, EnterpriseProjectID: "project",
				IOPS: 3000, Throughput: 125,
			},
			body: `{"volume":{
				"availability_zone":"az-1","volume_type":"GPSSD2","size":10,
				"name":"disk","description":"description","count":1,
				"backup_id":"backup","shareable":"true","multiattach":true,
				"metadata":{"hw:passthrough":"true"},"tags":{"key":"value"},
				"enterprise_project_id":"project","iops":3000,"throughput":125
			}}`,
		},
		{
			name: "existing SSD request omits performance options",
			opts: volumes.CreateOpts{AvailabilityZone: "az-1", VolumeType: "SSD", Size: 10},
			body: `{"volume":{"availability_zone":"az-1","volume_type":"SSD","size":10}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			th.SetupHTTP()
			defer th.TeardownHTTP()
			th.Mux.HandleFunc("/cloudvolumes", func(w http.ResponseWriter, r *http.Request) {
				th.TestMethod(t, r, "POST")
				th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
				th.TestJSONRequest(t, r, tt.body)
				w.Header().Set("Content-Type", "application/json")
				_, _ = fmt.Fprint(w, `{"job_id":"job-1"}`)
			})

			job, err := volumes.Create(client.ServiceClient(), tt.opts).ExtractJobResponse()
			th.AssertNoErr(t, err)
			th.AssertEquals(t, "job-1", job.JobID)
		})
	}
}

func TestGetExtendedVolume(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()
	th.Mux.HandleFunc("/os-vendor-volumes/disk-1", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"volume":{
			"id":"disk-1","name":"disk","volume_type":"GPSSD2","size":10,
			"created_at":"2020-03-27T15:35:03.000000",
			"updated_at":"2020-03-27T15:55:03.000000",
			"backup_id":"backup","enterprise_project_id":"enterprise-project",
			"service_type":"EVS","os-vol-tenant-attr:tenant_id":"project",
			"volume_image_metadata":{"image_id":"image","min_disk":10},
			"links":[{"href":"https://example.com/volumes/disk-1","rel":"self"}],
			"iops":{"frozened":false,"id":"iops-1","total_val":3000},
			"throughput":{"frozened":true,"id":"throughput-1","total_val":125}
		}}`)
	})

	volume, err := volumes.Get(client.ServiceClient(), "disk-1").Extract()
	th.AssertNoErr(t, err)
	if volume.IOPS == nil || volume.Throughput == nil {
		t.Fatal("missing performance information")
	}
	th.CheckDeepEquals(t, &volumes.QoS{ID: "iops-1", TotalVal: 3000}, volume.IOPS)
	th.CheckDeepEquals(t, &volumes.QoS{Frozened: true, ID: "throughput-1", TotalVal: 125}, volume.Throughput)
	th.AssertEquals(t, "EVS", volume.ServiceType)
	th.AssertEquals(t, "project", volume.OsVolTenantAttrTenantID)
	th.CheckDeepEquals(t, map[string]interface{}{"image_id": "image", "min_disk": float64(10)}, volume.ImageMetadata)
	th.CheckDeepEquals(t, []volumes.Link{{Href: "https://example.com/volumes/disk-1", Rel: "self"}}, volume.Links)
	th.AssertEquals(t, "backup", volume.BackupID)
	th.AssertEquals(t, "enterprise-project", volume.EnterpriseProjectID)
	th.AssertEquals(t, time.Date(2020, 3, 27, 15, 35, 3, 0, time.UTC), volume.CreatedAt)
	th.AssertEquals(t, time.Date(2020, 3, 27, 15, 55, 3, 0, time.UTC), volume.UpdatedAt)
}

func TestGetPerformanceValues(t *testing.T) {
	for _, tt := range []struct {
		name    string
		body    string
		present bool
		wantErr bool
	}{
		{name: "absent", body: `{"volume":{"id":"disk-1"}}`},
		{name: "null", body: `{"volume":{"iops":null,"throughput":null,"volume_image_metadata":null,"links":null}}`},
		{name: "zero values", body: `{"volume":{"iops":{"frozened":false,"total_val":0},"throughput":{"frozened":false,"total_val":0}}}`, present: true},
		{name: "invalid performance response", body: `{"volume":{"iops":{"total_val":"invalid"}}}`, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			th.SetupHTTP()
			defer th.TeardownHTTP()
			th.Mux.HandleFunc("/os-vendor-volumes/disk-1", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = fmt.Fprint(w, tt.body)
			})
			volume, err := volumes.Get(client.ServiceClient(), "disk-1").Extract()
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected response decoding error")
				}
				return
			}
			th.AssertNoErr(t, err)
			if tt.present {
				th.CheckDeepEquals(t, &volumes.QoS{}, volume.IOPS)
				th.CheckDeepEquals(t, &volumes.QoS{}, volume.Throughput)
			} else if volume.IOPS != nil || volume.Throughput != nil {
				t.Fatal("absent or null performance information should remain nil")
			}
		})
	}
}
