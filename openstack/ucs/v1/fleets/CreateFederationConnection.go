package fleets

import (
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/build"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
)

// CreateFederationConnectionOpts specifies the network for the federation connection.
type CreateFederationConnectionOpts struct {
	ProjectID string `json:"projectID" required:"true"`
	VPCID     string `json:"vpcID" required:"true"`
	SubnetID  string `json:"subnetID" required:"true"`
}

// CreateFederationConnection creates a federation VPC endpoint and returns its ID.
func CreateFederationConnection(client *golangsdk.ServiceClient, id string, opts CreateFederationConnectionOpts) (string, error) {
	b, err := build.RequestBody(opts, "")
	if err != nil {
		return "", err
	}

	raw, err := client.Post(client.ServiceURL("clustergroups", id, "connection"), b, nil, &golangsdk.RequestOpts{
		OkCodes: []int{201},
	})
	if err != nil {
		return "", err
	}

	var res struct {
		ID string `json:"id"`
	}
	return res.ID, extract.Into(raw.Body, &res)
}
