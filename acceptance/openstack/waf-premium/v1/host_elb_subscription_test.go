package v1

import (
	"fmt"
	"net/http"
	"testing"

	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
	fake "github.com/opentelekomcloud/gophertelekomcloud/testhelper/client"
)

func TestWafELBSubscriptionSetup(t *testing.T) {
	for _, tc := range []struct {
		name        string
		initialType int
		queryStatus int
		enableCode  int
		cleanupCode int
		wantCreated bool
		wantEnable  bool
		wantError   bool
		cleanupErr  bool
	}{
		{name: "create missing subscription", initialType: -1, wantEnable: true, wantCreated: true},
		{name: "preserve existing pay per use", initialType: 22},
		{name: "reject incompatible subscription", initialType: 2, wantError: true},
		{name: "propagate query error", queryStatus: http.StatusForbidden, wantError: true},
		{name: "propagate activation error", initialType: -1, wantEnable: true, enableCode: http.StatusForbidden, wantError: true},
		{name: "propagate cleanup error", initialType: -1, wantEnable: true, wantCreated: true, cleanupCode: http.StatusForbidden, cleanupErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th.SetupHTTP()
			defer th.TeardownHTTP()
			enabled := false
			disabled := false
			th.Mux.HandleFunc("/waf/subscription", func(w http.ResponseWriter, r *http.Request) {
				th.TestMethod(t, r, "GET")
				w.Header().Set("Content-Type", "application/json")
				if tc.queryStatus != 0 {
					w.WriteHeader(tc.queryStatus)
					_, _ = fmt.Fprint(w, `{"error_code":"WAF.00012001","error_msg":"forbidden"}`)
					return
				}
				_, _ = fmt.Fprintf(w, `{"type":%d,"resources":[]}`, tc.initialType)
			})
			th.Mux.HandleFunc("/waf/postpaid", func(w http.ResponseWriter, r *http.Request) {
				th.TestHeader(t, r, "X-Auth-Token", fake.TokenID)
				th.TestHeader(t, r, "region", "eu-de")
				th.AssertEquals(t, "0", r.URL.Query().Get("enterprise_project_id"))
				w.Header().Set("Content-Type", "application/json")
				if r.Method == "DELETE" {
					disabled = true
					if !enabled {
						t.Error("must not disable a subscription not created by this test")
					}
					if tc.cleanupCode != 0 {
						w.WriteHeader(tc.cleanupCode)
						_, _ = fmt.Fprint(w, `{"error_code":"WAF.00012001","error_msg":"forbidden"}`)
						return
					}
					_, _ = fmt.Fprint(w, `{}`)
					return
				}
				enabled = true
				th.TestMethod(t, r, "POST")
				th.TestJSONRequest(t, r, `{"console_area":"dt"}`)
				if tc.enableCode != 0 {
					w.WriteHeader(tc.enableCode)
					_, _ = fmt.Fprint(w, `{"error_code":"WAF.00012001","error_msg":"forbidden"}`)
					return
				}
				_, _ = fmt.Fprint(w, `{"type":22,"resources":[],"isNewUser":true}`)
			})
			client := fake.ServiceClient()
			client.RegionID = "eu-de"
			cleanup, err := enableWafELBTestSubscription(client)
			if tc.wantError {
				if err == nil {
					t.Fatal("expected subscription setup error")
				}
			} else {
				th.AssertNoErr(t, err)
			}
			th.AssertEquals(t, tc.wantCreated, cleanup != nil)
			if cleanup != nil {
				cleanupErr := cleanup()
				if tc.cleanupErr {
					if cleanupErr == nil {
						t.Fatal("expected subscription cleanup error")
					}
				} else {
					th.AssertNoErr(t, cleanupErr)
				}
			}
			th.AssertEquals(t, tc.wantEnable, enabled)
			th.AssertEquals(t, tc.wantCreated, disabled)
		})
	}
}
