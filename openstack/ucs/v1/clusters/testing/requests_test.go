package testing

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/common/pointerto"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/ucs/v1/clusters"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
	"github.com/opentelekomcloud/gophertelekomcloud/testhelper/client"
)

func TestCreate(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc("/clusters", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "POST")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestJSONRequest(t, r, createRequest)

		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, err := fmt.Fprint(w, createResponse)
		th.AssertNoErr(t, err)
	})

	opts := clusters.CreateOpts{
		Kind:       "Cluster",
		APIVersion: "v1",
		Metadata:   clusters.CreateMetadata{Name: "cce-cluster"},
		Spec: clusters.CreateSpec{
			Category:   "self",
			Type:       "turbo",
			Provider:   "cce",
			Country:    "DE",
			ManageType: "discrete",
		},
	}

	uid, err := clusters.Create(client.ServiceClient(), opts)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, clusterID, uid)
}

func TestCreateUnexpectedStatus(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc("/clusters", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	})

	_, err := clusters.Create(client.ServiceClient(), clusters.CreateOpts{
		Kind:       "Cluster",
		APIVersion: "v1",
		Metadata:   clusters.CreateMetadata{Name: "test"},
		Spec: clusters.CreateSpec{
			Category: "self", Type: "turbo", Provider: "tcloud",
			Country: "DE", ManageType: "discrete",
		},
	})
	var responseErr golangsdk.ErrUnexpectedResponseCode
	if !errors.As(err, &responseErr) || responseErr.Actual != http.StatusAccepted {
		t.Fatalf("expected an error for status 202, got %v", err)
	}
}

func TestGet(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc(fmt.Sprintf("/clusters/%s", clusterID), func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)

		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, err := fmt.Fprint(w, getResponse)
		th.AssertNoErr(t, err)
	})

	cluster, err := clusters.Get(client.ServiceClient(), clusterID)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, clusterID, cluster.Metadata.UID)
	th.AssertEquals(t, "cce", cluster.Spec.Provider)
	th.AssertEquals(t, "Available", cluster.Status.Phase)
}

func TestList(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc("/clusters", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestFormValues(t, r, map[string]string{
			"enablestatus":   "false",
			"clustergroupid": "fleet-1",
			"clusterids":     "cluster-1,cluster-2",
			"limit":          "10",
			"offset":         "20",
		})

		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, err := fmt.Fprint(w, listResponse)
		th.AssertNoErr(t, err)
	})

	res, err := clusters.List(client.ServiceClient(), clusters.ListOpts{
		EnableStatus:   pointerto.Bool(false),
		ClusterGroupID: "fleet-1",
		ClusterIDs:     "cluster-1,cluster-2",
		Limit:          10,
		Offset:         20,
	})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 1, res.Total)
	th.AssertEquals(t, 1, len(res.Items))
	th.AssertEquals(t, clusterID, res.Items[0].Metadata.UID)
}

func TestUpdate(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc(fmt.Sprintf("/clusters/%s", clusterID), func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "PUT")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestJSONRequest(t, r, updateRequest)

		w.WriteHeader(http.StatusOK)
		_, err := fmt.Fprint(w, `{}`)
		th.AssertNoErr(t, err)
	})

	opts := clusters.UpdateOpts{
		Kind:       "Cluster",
		APIVersion: "v1",
		Spec:       &clusters.UpdateSpec{Country: "AL", City: "AL"},
	}
	th.AssertNoErr(t, clusters.Update(client.ServiceClient(), clusterID, opts))
}

func TestDelete(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc(fmt.Sprintf("/clusters/%s", clusterID), func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "DELETE")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)

		w.WriteHeader(http.StatusOK)
	})

	th.AssertNoErr(t, clusters.Delete(client.ServiceClient(), clusterID))
}

func TestActivate(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc(fmt.Sprintf("/clusters/%s/activation", clusterID), func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "PUT")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)

		w.WriteHeader(http.StatusOK)
		_, err := fmt.Fprint(w, `{}`)
		th.AssertNoErr(t, err)
	})

	th.AssertNoErr(t, clusters.Activate(client.ServiceClient(), clusterID))
}

func TestGetAccessInfo(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc(fmt.Sprintf("/clusters/%s/accessinfo", clusterID), func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestFormValues(t, r, map[string]string{
			"vpcendpoint": "192.168.1.10",
			"region":      "eu-de",
		})

		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, err := fmt.Fprint(w, accessInfoResponse)
		th.AssertNoErr(t, err)
	})

	items, err := clusters.GetAccessInfo(client.ServiceClient(), clusterID, clusters.AccessInfoOpts{
		VPCEndpoint: "192.168.1.10",
		Region:      "eu-de",
	})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 2, len(items))
	th.AssertEquals(t, "Deployment", items[0]["kind"])
}

func TestListManaged(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc("/managedclusters", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestFormValues(t, r, map[string]string{
			"unimported": "true",
		})

		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, err := fmt.Fprint(w, listManagedResponse)
		th.AssertNoErr(t, err)
	})

	items, err := clusters.ListManaged(client.ServiceClient(), clusters.ListManagedOpts{
		Unimported: pointerto.Bool(true),
	})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 1, len(items))
	th.AssertEquals(t, "57ef11e7-7d72-11ee-a590-0255ac100b05", items[0].Metadata.UID)
}

func TestListVersions(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc("/config/registeredclusterversions", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)

		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, err := fmt.Fprint(w, listVersionsResponse)
		th.AssertNoErr(t, err)
	})

	versions, err := clusters.ListVersions(client.ServiceClient())
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 3, len(versions))
	th.AssertEquals(t, "v1.23", versions[0])
}
