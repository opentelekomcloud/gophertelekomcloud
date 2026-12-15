package testing

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/opentelekomcloud/gophertelekomcloud/openstack/identity/v3/agency"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
	mock "github.com/opentelekomcloud/gophertelekomcloud/testhelper/client"
)

func TestAgencyList(t *testing.T) {
	th.SetupHTTP()
	t.Cleanup(th.TeardownHTTP)

	th.Mux.HandleFunc("/OS-AGENCY/agencies", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", mock.TokenID)
		th.TestHeader(t, r, "Content-Type", "application/json")

		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprint(w, agencyListResponse)
	})

	opts := agency.ListOpts{}
	pages, err := agency.List(mock.ServiceClient(), opts).AllPages()
	th.AssertNoErr(t, err)

	agencies, err := agency.ExtractAgencies(pages)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 1, len(agencies))
	th.AssertEquals(t, "afca8ddf2e92469a8fd26a635da5206f", agencies[0].ID)
}

func TestAgencyDurationNormalization(t *testing.T) {
	cases := []struct {
		json     string
		expected string
	}{
		{`{"name":"a","duration":"FOREVER"}`, "FOREVER"},
		{`{"name":"a","duration":"ONEDAY"}`, "ONEDAY"},
		{`{"name":"a","duration":24}`, "ONEDAY"},
		{`{"name":"a","duration":72}`, "3"},
		{`{"name":"a","duration":"24"}`, "ONEDAY"},
		{`{"name":"a","duration":"72"}`, "3"},
		{`{"name":"a","duration":"1"}`, "0"},
		{`{"name":"a","duration":null}`, ""},
		{`{"name":"a"}`, ""},
	}
	for _, tc := range cases {
		var a agency.Agency
		err := json.Unmarshal([]byte(tc.json), &a)
		th.AssertNoErr(t, err)
		th.AssertEquals(t, tc.expected, a.Duration)
	}
}

func TestAgencyDurationRequestBody(t *testing.T) {
	createOpts := agency.CreateOpts{
		Name:            "test",
		DomainID:        "d1",
		DelegatedDomain: "d2",
		Duration:        "20",
	}
	b, err := createOpts.ToAgencyCreateMap()
	th.AssertNoErr(t, err)
	duration := b["agency"].(map[string]interface{})["duration"]
	th.AssertDeepEquals(t, 20, duration)

	createOpts.Duration = "FOREVER"
	b, err = createOpts.ToAgencyCreateMap()
	th.AssertNoErr(t, err)
	duration = b["agency"].(map[string]interface{})["duration"]
	th.AssertEquals(t, "FOREVER", duration)

	updateOpts := agency.UpdateOpts{Duration: "72"}
	b, err = updateOpts.ToAgencyUpdateMap()
	th.AssertNoErr(t, err)
	duration = b["agency"].(map[string]interface{})["duration"]
	th.AssertDeepEquals(t, 72, duration)

	// empty duration must be omitted entirely
	updateOpts = agency.UpdateOpts{Description: "d"}
	b, err = updateOpts.ToAgencyUpdateMap()
	th.AssertNoErr(t, err)
	_, present := b["agency"].(map[string]interface{})["duration"]
	th.AssertEquals(t, false, present)
}
