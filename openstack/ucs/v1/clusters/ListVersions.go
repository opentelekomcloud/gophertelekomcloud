package clusters

import (
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
)

// ListVersions lists Kubernetes versions supported for cluster registration.
func ListVersions(client *golangsdk.ServiceClient) ([]string, error) {
	raw, err := client.Get(client.ServiceURL("config", "registeredclusterversions"), nil, nil)
	if err != nil {
		return nil, err
	}

	var res struct {
		Versions []string `json:"versions"`
	}
	return res.Versions, extract.Into(raw.Body, &res)
}
