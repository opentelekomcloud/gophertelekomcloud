package recyclebin_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/opentelekomcloud/gophertelekomcloud/openstack/evs/v3/recyclebin"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
	"github.com/opentelekomcloud/gophertelekomcloud/testhelper/client"
)

func TestGet(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()
	th.Mux.HandleFunc("/v3/project-id/recycle-bin-volumes/volume-id", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		_, err := fmt.Fprint(w, `{"volume":{"id":"volume-id","name":"test","description":"disk","status":"restorable",
			"attachments":[{"attached_at":"2019-01-15T01:48:07.432000","attachment_id":"attachment","device":"/dev/vdb","host_name":"host","id":"id","server_id":"server","volume_id":"volume-id"}],
			"multiattach":false,"size":10,"metadata":{"hw:passthrough":"true","nested":{"key":"value"}},
			"bootable":"false","tags":{"key":"value"},"availability_zone":"AZ2","created_at":"2019-01-15T01:48:07.432000",
			"service_type":"EVS","updated_at":"2019-01-15T01:54:35.369000","volume_type":"SATA","enterprise_project_id":"0",
			"plan_delete_at":"2019-01-22T01:54:30.255000","pre_deleted_at":"2019-01-15T01:54:30.255000","volume_image_metadata":{},"wwn":"wwn"}}`)
		if err != nil {
			return
		}
	})
	c := client.ServiceClient()
	c.Endpoint += "v3/project-id/"
	res, err := recyclebin.Get(c, "volume-id")
	th.AssertNoErr(t, err)
	th.AssertDeepEquals(t, recyclebin.Volume{
		ID: "volume-id", Name: "test", Description: "disk", Status: "restorable",
		Attachments: []recyclebin.Attachment{{AttachedAt: "2019-01-15T01:48:07.432000", AttachmentID: "attachment", Device: "/dev/vdb", HostName: "host", ID: "id", ServerID: "server", VolumeID: "volume-id"}},
		Multiattach: json.RawMessage(`false`), Size: 10, Metadata: map[string]json.RawMessage{"hw:passthrough": json.RawMessage(`"true"`), "nested": json.RawMessage(`{"key":"value"}`)},
		Bootable: "false", Tags: map[string]string{"key": "value"}, AvailabilityZone: "AZ2", CreatedAt: "2019-01-15T01:48:07.432000",
		ServiceType: "EVS", UpdatedAt: "2019-01-15T01:54:35.369000", VolumeType: "SATA", EnterpriseProjectID: "0",
		PlanDeleteAt: "2019-01-22T01:54:30.255000", PreDeletedAt: "2019-01-15T01:54:30.255000", VolumeImageMetadata: json.RawMessage(`{}`), WWN: "wwn",
	}, *res)
}

func TestGetTableTypesAndEmptyCollections(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()
	th.Mux.HandleFunc("/recycle-bin-volumes/volume-id", func(w http.ResponseWriter, r *http.Request) {
		_, err := fmt.Fprint(w, `{"volume":{"multiattach":"false","volume_image_metadata":"","attachments":[],"tags":{},"metadata":{}}}`)
		if err != nil {
			return
		}
	})
	res, err := recyclebin.Get(client.ServiceClient(), "volume-id")
	th.AssertNoErr(t, err)
	th.AssertEquals(t, `"false"`, string(res.Multiattach))
	th.AssertEquals(t, `""`, string(res.VolumeImageMetadata))
	th.AssertEquals(t, 0, len(res.Attachments))
	th.AssertEquals(t, 0, len(res.Metadata))
	th.AssertEquals(t, 0, len(res.Tags))
}

func TestGetErrors(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
	}{
		{400, `{"error":{"code":"invalid","message":"bad request"}}`}, {200, `invalid`}, {200, `{"volume":{"size":"invalid"}}`},
	} {
		t.Run(fmt.Sprint(tc.status, tc.body), func(t *testing.T) {
			th.SetupHTTP()
			defer th.TeardownHTTP()
			th.Mux.HandleFunc("/recycle-bin-volumes/volume-id", func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, err := fmt.Fprint(w, tc.body)
				if err != nil {
					return
				}
			})
			if _, err := recyclebin.Get(client.ServiceClient(), "volume-id"); err == nil {
				t.Fatal("expected response error")
			}
		})
	}
}
