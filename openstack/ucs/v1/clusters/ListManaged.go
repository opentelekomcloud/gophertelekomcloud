package clusters

import (
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
)

// ListManagedOpts filters and paginates CCE clusters.
type ListManagedOpts struct {
	Unimported *bool `q:"unimported"`
	Limit      int   `q:"limit"`
	Offset     int   `q:"offset"`
}

// ListManaged lists CCE clusters.
func ListManaged(client *golangsdk.ServiceClient, opts ListManagedOpts) ([]Cluster, error) {
	url, err := golangsdk.NewURLBuilder().WithEndpoints("managedclusters").WithQueryParams(&opts).Build()
	if err != nil {
		return nil, err
	}

	raw, err := client.Get(client.ServiceURL(url.String()), nil, nil)
	if err != nil {
		return nil, err
	}

	var res []Cluster
	return res, extract.Into(raw.Body, &res)
}
