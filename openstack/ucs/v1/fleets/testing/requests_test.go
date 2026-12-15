package testing

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/iotest"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/common/pointerto"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/ucs/v1/clusters"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/ucs/v1/fleets"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
	"github.com/opentelekomcloud/gophertelekomcloud/testhelper/client"
)

type responseBody struct {
	io.Reader
	closed   bool
	closeErr error
}

func (b *responseBody) Close() error {
	b.closed = true
	return b.closeErr
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestEmptyResponseOperationsCloseBody(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	tests := []struct {
		name   string
		status int
		call   func(*golangsdk.ServiceClient) error
	}{
		{"cluster activate", 200, func(c *golangsdk.ServiceClient) error { return clusters.Activate(c, clusterID) }},
		{"cluster delete", 200, func(c *golangsdk.ServiceClient) error { return clusters.Delete(c, clusterID) }},
		{"cluster update", 200, func(c *golangsdk.ServiceClient) error {
			return clusters.Update(c, clusterID, clusters.UpdateOpts{Kind: "Cluster", APIVersion: "v1"})
		}},
		{"fleet add cluster", 200, func(c *golangsdk.ServiceClient) error {
			return fleets.AddCluster(c, clusterID, fleets.AddClusterOpts{ClusterGroupID: fleetID})
		}},
		{"fleet add clusters", 200, func(c *golangsdk.ServiceClient) error {
			return fleets.AddClusters(c, fleetID, fleets.AddClustersOpts{})
		}},
		{"fleet delete", 200, func(c *golangsdk.ServiceClient) error { return fleets.Delete(c, fleetID) }},
		{"federation disable", 200, func(c *golangsdk.ServiceClient) error { return fleets.DisableFederation(c, fleetID) }},
		{"federation enable", 201, func(c *golangsdk.ServiceClient) error {
			return fleets.EnableFederation(c, fleetID, fleets.EnableFederationOpts{})
		}},
		{"fleet remove cluster", 200, func(c *golangsdk.ServiceClient) error { return fleets.RemoveCluster(c, clusterID) }},
		{"fleet update", 200, func(c *golangsdk.ServiceClient) error {
			return fleets.Update(c, fleetID, fleets.UpdateOpts{Description: pointerto.String("")})
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := strings.NewReader(`{"result":"ok"}`)
			body := &responseBody{Reader: reader}
			c := client.ServiceClient()
			c.HTTPClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: tt.status, Header: make(http.Header), Body: body, Request: r}, nil
			})

			th.AssertNoErr(t, tt.call(c))
			if !body.closed || reader.Len() != 0 {
				t.Fatal("response body was not fully read and closed")
			}
		})
	}
}

func TestEmptyResponseBodyErrors(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	readErr := errors.New("read error")
	closeErr := errors.New("close error")
	body := &responseBody{Reader: iotest.ErrReader(readErr), closeErr: closeErr}
	c := client.ServiceClient()
	c.HTTPClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: body, Request: r}, nil
	})

	err := fleets.Delete(c, fleetID)
	if !errors.Is(err, readErr) || !errors.Is(err, closeErr) || !body.closed {
		t.Fatalf("expected read and close errors, got %v (closed: %t)", err, body.closed)
	}
}

func TestCreate(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc("/clustergroups", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "POST")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestJSONRequest(t, r, createRequest)

		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, err := fmt.Fprint(w, createResponse)
		th.AssertNoErr(t, err)
	})

	opts := fleets.CreateOpts{
		Metadata: fleets.CreateMetadata{Name: "group02281605"},
		Spec: &fleets.CreateSpec{
			ClusterIDs:  []string{"514c1a3c-8ec7-11ec-b384-0255ac100189"},
			Description: "test fleet",
		},
	}

	uid, err := fleets.Create(client.ServiceClient(), opts)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, fleetID, uid)
}

func TestGet(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc(fmt.Sprintf("/clustergroups/%s", fleetID), func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)

		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, err := fmt.Fprint(w, getResponse)
		th.AssertNoErr(t, err)
	})

	fleet, err := fleets.Get(client.ServiceClient(), fleetID)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, fleetID, fleet.Metadata.UID)
	th.AssertEquals(t, "e2f27cc6-82b5-11ee-84e3-0255ac100032", fleet.Spec.FederationID)
}

func TestList(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc("/clustergroups", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)

		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, err := fmt.Fprint(w, listResponse)
		th.AssertNoErr(t, err)
	})

	res, err := fleets.List(client.ServiceClient(), fleets.ListOpts{})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 1, res.Total)
	th.AssertEquals(t, fleetID, res.Items[0].Metadata.UID)
}

func TestUpdate(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc(fmt.Sprintf("/clustergroups/%s/description", fleetID), func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "PUT")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestJSONRequest(t, r, updateRequest)

		w.WriteHeader(http.StatusOK)
		_, err := fmt.Fprint(w, `{}`)
		th.AssertNoErr(t, err)
	})

	opts := fleets.UpdateOpts{Description: pointerto.String("new description")}
	th.AssertNoErr(t, fleets.Update(client.ServiceClient(), fleetID, opts))
}

func TestUpdateEmptyDescription(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc(fmt.Sprintf("/clustergroups/%s/description", fleetID), func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "PUT")
		th.TestJSONRequest(t, r, `{"description": ""}`)
		w.WriteHeader(http.StatusOK)
	})

	err := fleets.Update(client.ServiceClient(), fleetID, fleets.UpdateOpts{Description: pointerto.String("")})
	th.AssertNoErr(t, err)
}

func TestDelete(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc(fmt.Sprintf("/clustergroups/%s", fleetID), func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "DELETE")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)

		w.WriteHeader(http.StatusOK)
	})

	th.AssertNoErr(t, fleets.Delete(client.ServiceClient(), fleetID))
}

func TestAddCluster(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc(fmt.Sprintf("/clusters/%s/join", clusterID), func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "POST")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestJSONRequest(t, r, addClusterRequest)

		w.WriteHeader(http.StatusOK)
		_, err := fmt.Fprint(w, `{}`)
		th.AssertNoErr(t, err)
	})

	opts := fleets.AddClusterOpts{ClusterGroupID: fleetID}
	th.AssertNoErr(t, fleets.AddCluster(client.ServiceClient(), clusterID, opts))
}

func TestAddClusters(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc(fmt.Sprintf("/clustergroups/%s/associatedclusters", fleetID), func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "PUT")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestJSONRequest(t, r, addClustersRequest)

		w.WriteHeader(http.StatusOK)
		_, err := fmt.Fprint(w, `{}`)
		th.AssertNoErr(t, err)
	})

	opts := fleets.AddClustersOpts{ClusterIDs: []string{clusterID}}
	th.AssertNoErr(t, fleets.AddClusters(client.ServiceClient(), fleetID, opts))
}

func TestRemoveCluster(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc(fmt.Sprintf("/clusters/%s/unjoin", clusterID), func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "POST")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)

		w.WriteHeader(http.StatusOK)
		_, err := fmt.Fprint(w, `{}`)
		th.AssertNoErr(t, err)
	})

	th.AssertNoErr(t, fleets.RemoveCluster(client.ServiceClient(), clusterID))
}

func TestEnableFederation(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc(fmt.Sprintf("/clustergroups/%s/federations", fleetID), func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "POST")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestFormValues(t, r, map[string]string{"retryjoinall": "false"})

		w.WriteHeader(http.StatusCreated)
		_, err := fmt.Fprint(w, `{}`)
		th.AssertNoErr(t, err)
	})

	th.AssertNoErr(t, fleets.EnableFederation(client.ServiceClient(), fleetID, fleets.EnableFederationOpts{
		RetryJoinAll: pointerto.Bool(false),
	}))
}

func TestEnableFederationUnexpectedStatus(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc(fmt.Sprintf("/clustergroups/%s/federations", fleetID), func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "POST")
		w.WriteHeader(http.StatusAccepted)
	})

	err := fleets.EnableFederation(client.ServiceClient(), fleetID, fleets.EnableFederationOpts{})
	var responseErr golangsdk.ErrUnexpectedResponseCode
	if !errors.As(err, &responseErr) || responseErr.Actual != http.StatusAccepted {
		t.Fatalf("expected an error for status 202, got %v", err)
	}
}

func TestDisableFederation(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc(fmt.Sprintf("/clustergroups/%s/federations", fleetID), func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "DELETE")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)

		w.WriteHeader(http.StatusOK)
	})

	th.AssertNoErr(t, fleets.DisableFederation(client.ServiceClient(), fleetID))
}

func TestGetFederationProgress(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc(fmt.Sprintf("/clustergroups/%s/federations/progress", fleetID), func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)

		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, err := fmt.Fprint(w, federationProgressResponse)
		th.AssertNoErr(t, err)
	})

	job, err := fleets.GetFederationProgress(client.ServiceClient(), fleetID)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, "Success", job.Status.Phase)
	th.AssertEquals(t, 1, len(job.Spec.SubJobs))
	th.AssertEquals(t, "69694819-67dc-44ac-ab6e-9b18087c5c4c", job.Spec.SubJobs[0].Spec.ExtendParam["JobExtendParamKeyElbID"])
}

func TestCreateFederationCert(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc(fmt.Sprintf("/clustergroups/%s/cert", fleetID), func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "POST")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestJSONRequest(t, r, createFederationCertRequest)

		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, err := fmt.Fprint(w, kubeconfigResponse)
		th.AssertNoErr(t, err)
	})

	kc, err := fleets.CreateFederationCert(client.ServiceClient(), fleetID, fleets.CreateFederationCertOpts{
		ProjectID: "08d44be1ef00d22e2f6fc0061f54a2f1",
		VPCID:     "11c9fe72-5a90-4295-bcfe-774726fb9066",
		SubnetID:  "0de91d89-1e06-4e24-b371-35d5d3d3779b",
		Duration:  30,
	})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, "demo", kc.CurrentContext)
	th.AssertEquals(t, 1, len(kc.Clusters))
}

func TestCreateFederationConnection(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc(fmt.Sprintf("/clustergroups/%s/connection", fleetID), func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "POST")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestJSONRequest(t, r, createFederationConnectionRequest)

		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, err := fmt.Fprint(w, createFederationConnectionResponse)
		th.AssertNoErr(t, err)
	})

	vpcepID, err := fleets.CreateFederationConnection(client.ServiceClient(), fleetID, fleets.CreateFederationConnectionOpts{
		ProjectID: "08d44be1ef00d22e2f6fc0061f54a2f1",
		VPCID:     "11c9fe72-5a90-4295-bcfe-774726fb9066",
		SubnetID:  "0de91d89-1e06-4e24-b371-35d5d3d3779b",
	})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, "b8c9c1dc-b10f-4644-bc5f-e557efa63782", vpcepID)
}

func TestDownloadFederationKubeconfig(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc(fmt.Sprintf("/clustergroups/%s/kubeconfig", fleetID), func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "POST")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestJSONRequest(t, r, downloadFederationKubeconfigRequest)

		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, err := fmt.Fprint(w, kubeconfigResponse)
		th.AssertNoErr(t, err)
	})

	kc, err := fleets.DownloadFederationKubeconfig(client.ServiceClient(), fleetID, fleets.DownloadFederationKubeconfigOpts{
		Duration: 30,
	})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, "demo", kc.CurrentContext)
	th.AssertEquals(t, "https://192.168.1.10:5443", kc.Clusters[0].Cluster.Server)
}
