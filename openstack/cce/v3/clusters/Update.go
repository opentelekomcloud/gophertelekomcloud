package clusters

import (
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/build"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
)

// UpdateOpts contains all the values needed to update a new cluster
type UpdateOpts struct {
	Spec UpdateSpec `json:"spec" required:"true"`
}

type UpdateSpec struct {
	// Cluster description
	Description string `json:"description,omitempty"`
	// Custom IAM agency name for the cluster; not described in the reviewed OTC update documentation.
	AgencyName string `json:"agencyName,omitempty"`
	// Default node network settings. Changing the security group does not rebind existing nodes.
	HostNetwork *UpdateHostNetworkSpec `json:"hostNetwork,omitempty"`
}

type UpdateHostNetworkSpec struct {
	SecurityGroupId string `json:"SecurityGroup,omitempty"`
}

// Update updates the specified cluster's settings.
func Update(client *golangsdk.ServiceClient, clusterId string, opts UpdateOpts) (*Clusters, error) {
	b, err := build.RequestBody(opts, "")
	if err != nil {
		return nil, err
	}

	// PUT /api/v3/projects/{project_id}/clusters/{cluster_id}
	raw, err := client.Put(client.ServiceURL("clusters", clusterId), b, nil, &golangsdk.RequestOpts{
		OkCodes: []int{200},
	})
	if err != nil {
		return nil, err
	}

	var res Clusters
	return &res, extract.Into(raw.Body, &res)
}
