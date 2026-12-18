package fleets

import (
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/build"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
)

// CreateFederationCertOpts specifies the connection and certificate parameters.
type CreateFederationCertOpts struct {
	ProjectID string `json:"projectID" required:"true"`
	VPCID     string `json:"vpcID" required:"true"`
	SubnetID  string `json:"subnetID" required:"true"`
	Duration  int    `json:"duration" required:"true"`
}

// CreateFederationCert creates a federation connection and returns its kubeconfig.
func CreateFederationCert(client *golangsdk.ServiceClient, id string, opts CreateFederationCertOpts) (*KubeConfig, error) {
	b, err := build.RequestBody(opts, "")
	if err != nil {
		return nil, err
	}

	raw, err := client.Post(client.ServiceURL("clustergroups", id, "cert"), b, nil, &golangsdk.RequestOpts{
		OkCodes: []int{201},
	})
	if err != nil {
		return nil, err
	}

	var res KubeConfig
	return &res, extract.Into(raw.Body, &res)
}
