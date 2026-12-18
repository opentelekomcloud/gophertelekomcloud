package fleets

import (
	"errors"
	"io"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/build"
)

// AddClustersOpts specifies the clusters to associate with a fleet.
type AddClustersOpts struct {
	ClusterIDs []string `json:"clusterIds,omitempty"`
}

// AddClusters adds one or more clusters to a fleet via PUT /v1/clustergroups/{id}/associatedclusters.
func AddClusters(client *golangsdk.ServiceClient, id string, opts AddClustersOpts) error {
	b, err := build.RequestBody(opts, "")
	if err != nil {
		return err
	}

	raw, err := client.Put(client.ServiceURL("clustergroups", id, "associatedclusters"), b, nil, &golangsdk.RequestOpts{
		OkCodes: []int{200},
	})
	if err != nil {
		return err
	}
	_, err = io.Copy(io.Discard, raw.Body)
	return errors.Join(err, raw.Body.Close())
}
