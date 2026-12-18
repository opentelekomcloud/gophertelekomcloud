package fleets

import (
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
)

// GetFederationProgress retrieves the federation enabling job.
func GetFederationProgress(client *golangsdk.ServiceClient, id string) (*Job, error) {
	raw, err := client.Get(client.ServiceURL("clustergroups", id, "federations", "progress"), nil, nil)
	if err != nil {
		return nil, err
	}

	var res Job
	return &res, extract.Into(raw.Body, &res)
}
