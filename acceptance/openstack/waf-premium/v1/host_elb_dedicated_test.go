package v1

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/opentelekomcloud/gophertelekomcloud/openstack/common/pointerto"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/waf-premium/v1/instances"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
	fake "github.com/opentelekomcloud/gophertelekomcloud/testhelper/client"
)

func TestWafELBDedicatedInstanceSetup(t *testing.T) {
	for _, tc := range []struct {
		name             string
		createCode       int
		response         string
		wantCreateError  bool
		readinessFailure bool
		deleteCode       int
		wantCleanupError bool
	}{
		{name: "documented response", createCode: http.StatusOK},
		{name: "legacy response", createCode: http.StatusCreated},
		{name: "cleanup after readiness failure", createCode: http.StatusOK, readinessFailure: true},
		{name: "creation error", createCode: http.StatusForbidden, wantCreateError: true},
		{name: "missing instance ID", createCode: http.StatusOK, response: `{"instances":[]}`, wantCreateError: true},
		{name: "cleanup error", createCode: http.StatusOK, deleteCode: http.StatusForbidden, wantCleanupError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th.SetupHTTP()
			defer th.TeardownHTTP()
			deleteAttempted := false
			deleted := false
			th.Mux.HandleFunc("/premium-waf/instance", func(w http.ResponseWriter, r *http.Request) {
				th.TestMethod(t, r, "POST")
				th.TestHeader(t, r, "X-Auth-Token", fake.TokenID)
				th.TestJSONRequest(t, r, `{
					"chargemode":30,"region":"eu-de","available_zone":"eu-de-01","arch":"x86",
					"instancename":"sdk-waf-elb-instance","specification":"waf.instance.enterprise",
					"cpu_flavor":"test-flavor","vpc_id":"test-vpc","subnet_id":"test-network",
					"security_group":["test-security-group"],"count":1,"res_tenant":true
				}`)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.createCode)
				switch {
				case tc.createCode == http.StatusForbidden:
					_, _ = fmt.Fprint(w, `{"error_msg":"forbidden"}`)
				case tc.response != "":
					_, _ = fmt.Fprint(w, tc.response)
				default:
					_, _ = fmt.Fprint(w, `{"instances":[{"id":"test-instance","name":"sdk-waf-elb-instance"}]}`)
				}
			})
			th.Mux.HandleFunc("/premium-waf/instance/test-instance", func(w http.ResponseWriter, r *http.Request) {
				th.TestHeader(t, r, "X-Auth-Token", fake.TokenID)
				w.Header().Set("Content-Type", "application/json")
				if r.Method == "DELETE" {
					deleteAttempted = true
					if tc.deleteCode != 0 {
						w.WriteHeader(tc.deleteCode)
						_, _ = fmt.Fprint(w, `{"error_msg":"forbidden"}`)
						return
					}
					deleted = true
					_, _ = fmt.Fprint(w, `{}`)
					return
				}
				th.TestMethod(t, r, "GET")
				if deleted {
					w.WriteHeader(http.StatusNotFound)
					_, _ = fmt.Fprint(w, `{"error_msg":"not found"}`)
					return
				}
				th.AssertEquals(t, true, tc.readinessFailure)
				_, _ = fmt.Fprint(w, `{"id":"test-instance","run_status":4}`)
			})

			client := fake.ServiceClient()
			id, cleanup, err := createWafELBDedicatedTestInstance(client, instances.CreateOpts{
				ChargeMode: 30, Region: "eu-de", AvailabilityZone: "eu-de-01", Architecture: "x86",
				InstanceName: "sdk-waf-elb-instance", Specification: "waf.instance.enterprise",
				Flavor: "test-flavor", VpcId: "test-vpc", SubnetId: "test-network",
				SecurityGroupsId: []string{"test-security-group"}, Count: 1, ResTenant: pointerto.Bool(true),
			})
			if tc.wantCreateError {
				if err == nil {
					t.Fatal("expected instance creation error")
				}
				th.AssertEquals(t, "", id)
				th.AssertEquals(t, true, cleanup == nil)
				th.AssertEquals(t, false, deleteAttempted)
				return
			}
			th.AssertNoErr(t, err)
			th.AssertEquals(t, "test-instance", id)
			if cleanup == nil {
				t.Fatal("expected owned instance cleanup")
			}
			if tc.readinessFailure {
				if err := waitForInstanceToBeCreated(client, 1, id); err == nil {
					t.Fatal("expected instance readiness error")
				}
			}
			cleanupErr := cleanup()
			if tc.wantCleanupError {
				if cleanupErr == nil {
					t.Fatal("expected instance cleanup error")
				}
			} else {
				th.AssertNoErr(t, cleanupErr)
				th.AssertEquals(t, true, deleted)
			}
			th.AssertEquals(t, true, deleteAttempted)
		})
	}
}
