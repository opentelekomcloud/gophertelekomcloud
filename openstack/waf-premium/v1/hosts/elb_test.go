package hosts_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/common/pointerto"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/waf-premium/v1/hosts"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
	fake "github.com/opentelekomcloud/gophertelekomcloud/testhelper/client"
)

const elbHostResponse = `{
	"id":"host-id","hostname":"app.example.com","policyid":"policy-id",
	"mode":"elb-shared","loadbalancer_id":"lb-id","listener_id":"listener-id",
	"protocol_port":80,"pool_ids":["pool-id"],"web_tag":"website","description":"remarks"
}`

func TestCreateELBHost(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts hosts.CreateOpts
		body string
	}{
		{
			name: "all listeners",
			opts: hosts.CreateOpts{
				Hostname: "app.example.com", Mode: "elb-shared",
				LoadbalancerId: "lb-id", ProtocolPort: pointerto.Int(0),
			},
			body: `{"hostname":"app.example.com","mode":"elb-shared","loadbalancer_id":"lb-id",
				"protocol_port":0,"web_tag":"","description":""}`,
		},
		{
			name: "specific listener",
			opts: hosts.CreateOpts{
				Hostname: "app.example.com", Mode: "elb-shared",
				LoadbalancerId: "lb-id", ListenerId: "listener-id", ProtocolPort: pointerto.Int(80),
				CertificateId: "certificate-id", CertificateName: "certificate-name",
				PolicyId: "policy-id", WebTag: "website", Description: "remarks",
			},
			body: `{"hostname":"app.example.com","mode":"elb-shared","loadbalancer_id":"lb-id",
				"listener_id":"listener-id","protocol_port":80,"certificateid":"certificate-id","certificatename":"certificate-name",
				"policyid":"policy-id","web_tag":"website","description":"remarks"}`,
		},
		{
			name: "specific listener without optional identifiers",
			opts: hosts.CreateOpts{
				Hostname: "app.example.com", Mode: "elb-shared",
				LoadbalancerId: "lb-id", ListenerId: "listener-id", ProtocolPort: pointerto.Int(80),
			},
			body: `{"hostname":"app.example.com","mode":"elb-shared","loadbalancer_id":"lb-id",
				"listener_id":"listener-id","protocol_port":80,"web_tag":"","description":""}`,
		},
		{
			name: "dedicated explicit empty server",
			opts: hosts.CreateOpts{
				Hostname: "app.example.com", Proxy: pointerto.Bool(false), Server: []hosts.PremiumWafServer{},
			},
			body: `{"hostname":"app.example.com","proxy":false,"server":[],
				"certificateid":"","certificatename":"","policyid":"","web_tag":"","description":""}`,
		},
		{
			name: "dedicated unchanged",
			opts: hosts.CreateOpts{
				Hostname: "app.example.com", Proxy: pointerto.Bool(false),
				Server: []hosts.PremiumWafServer{{
					FrontProtocol: "HTTP", BackProtocol: "HTTP", Address: "192.0.2.1",
					Port: 80, Type: "ipv4", VpcId: "vpc-id",
				}},
			},
			body: `{"hostname":"app.example.com","proxy":false,"server":[{
				"front_protocol":"HTTP","back_protocol":"HTTP","address":"192.0.2.1",
				"port":80,"type":"ipv4","vpc_id":"vpc-id","weight":0}],
				"certificateid":"","certificatename":"","policyid":"","web_tag":"","description":""}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th.SetupHTTP()
			defer th.TeardownHTTP()
			th.Mux.HandleFunc("/premium-waf/host", func(w http.ResponseWriter, r *http.Request) {
				th.TestMethod(t, r, "POST")
				th.TestHeader(t, r, "X-Auth-Token", fake.TokenID)
				th.TestHeader(t, r, "Content-Type", "application/json")
				th.TestJSONRequest(t, r, tc.body)
				w.Header().Set("Content-Type", "application/json")
				_, _ = fmt.Fprint(w, elbHostResponse)
			})
			result, err := hosts.Create(fake.ServiceClient(), tc.opts)
			th.AssertNoErr(t, err)
			th.AssertEquals(t, "host-id", result.ID)
			th.AssertEquals(t, "lb-id", result.LoadbalancerId)
			th.AssertEquals(t, "listener-id", result.ListenerId)
			th.AssertEquals(t, 80, result.ProtocolPort)
			th.AssertEquals(t, "elb-shared", result.Mode)
			th.AssertDeepEquals(t, []string{"pool-id"}, result.PoolIds)
		})
	}
}

func TestCreateHostRequiredInputs(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts hosts.CreateOpts
	}{
		{name: "dedicated proxy", opts: hosts.CreateOpts{Hostname: "app.example.com", Server: []hosts.PremiumWafServer{{}}}},
		{name: "dedicated server", opts: hosts.CreateOpts{Hostname: "app.example.com", Proxy: pointerto.Bool(false)}},
		{name: "ELB load balancer", opts: hosts.CreateOpts{Hostname: "app.example.com", Mode: "elb-shared", ProtocolPort: pointerto.Int(0)}},
		{name: "ELB port", opts: hosts.CreateOpts{Hostname: "app.example.com", Mode: "elb-shared", LoadbalancerId: "lb-id"}},
		{name: "hostname", opts: hosts.CreateOpts{Mode: "elb-shared", LoadbalancerId: "lb-id", ProtocolPort: pointerto.Int(0)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th.SetupHTTP()
			defer th.TeardownHTTP()
			th.Mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				t.Error("invalid input must not send an HTTP request")
			})
			_, err := hosts.Create(fake.ServiceClient(), tc.opts)
			if err == nil {
				t.Fatal("expected missing-input error")
			}
		})
	}
}

func TestELBHostResponses(t *testing.T) {
	for _, method := range []string{"GET", "PUT", "LIST"} {
		t.Run(method, func(t *testing.T) {
			th.SetupHTTP()
			defer th.TeardownHTTP()
			path := "/premium-waf/host/host-id"
			if method == "LIST" {
				path = "/premium-waf/host"
			}
			th.Mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
				wantMethod := method
				if method == "LIST" {
					wantMethod = "GET"
				}
				th.TestMethod(t, r, wantMethod)
				w.Header().Set("Content-Type", "application/json")
				if method == "LIST" {
					_, _ = fmt.Fprintf(w, `{"items":[%s],"total":1}`, elbHostResponse)
				} else {
					_, _ = fmt.Fprint(w, elbHostResponse)
				}
			})
			var result *hosts.Host
			var err error
			switch method {
			case "GET":
				result, err = hosts.Get(fake.ServiceClient(), "host-id")
			case "PUT":
				result, err = hosts.Update(fake.ServiceClient(), "host-id", hosts.UpdateOpts{Description: "remarks"})
			case "LIST":
				var items []hosts.Host
				items, err = hosts.List(fake.ServiceClient(), hosts.ListOpts{})
				th.AssertNoErr(t, err)
				th.AssertEquals(t, 1, len(items))
				result = &items[0]
			}
			th.AssertNoErr(t, err)
			th.AssertEquals(t, "lb-id", result.LoadbalancerId)
			th.AssertEquals(t, "listener-id", result.ListenerId)
			th.AssertEquals(t, 80, result.ProtocolPort)
			th.AssertEquals(t, "elb-shared", result.Mode)
			th.AssertDeepEquals(t, []string{"pool-id"}, result.PoolIds)
		})
	}
}

func TestCreateELBHostErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{name: "API error", status: http.StatusBadRequest, body: `{"error_code":"WAF.0001","error_msg":"invalid host"}`},
		{name: "decode error", status: http.StatusOK, body: `{"id":`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th.SetupHTTP()
			defer th.TeardownHTTP()
			th.Mux.HandleFunc("/premium-waf/host", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = fmt.Fprint(w, tc.body)
			})
			_, err := hosts.Create(fake.ServiceClient(), hosts.CreateOpts{
				Hostname: "app.example.com", Mode: "elb-shared",
				LoadbalancerId: "lb-id", ProtocolPort: pointerto.Int(0),
			})
			if err == nil {
				t.Fatal("expected API or response decoding error")
			}
			if tc.status == http.StatusBadRequest {
				if _, ok := err.(golangsdk.ErrDefault400); !ok || !strings.Contains(err.Error(), "WAF.0001") {
					t.Fatalf("API error was not preserved: %v", err)
				}
			}
		})
	}
}
