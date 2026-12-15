package clusters

import (
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
)

// AccessInfoOpts specifies the network endpoint for a privately accessed cluster.
type AccessInfoOpts struct {
	VPCEndpoint string `q:"vpcendpoint"`
	Region      string `q:"region"`
}

// GetAccessInfo retrieves access manifests for an attached cluster.
// The agent certificate can be downloaded only once.
func GetAccessInfo(client *golangsdk.ServiceClient, id string, opts AccessInfoOpts) ([]map[string]interface{}, error) {
	url, err := golangsdk.NewURLBuilder().WithEndpoints("clusters", id, "accessinfo").WithQueryParams(&opts).Build()
	if err != nil {
		return nil, err
	}

	raw, err := client.Get(client.ServiceURL(url.String()), nil, nil)
	if err != nil {
		return nil, err
	}

	var res []map[string]interface{}
	return res, extract.Into(raw.Body, &res)
}
