package snapshots

import (
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
)

type ListOpts struct {
	// Name is an existing filter not described in the reviewed OTC documentation.
	Name   string `q:"name"`
	Status string `q:"status"`
	// VolumeID and ID are existing filters not described in the reviewed OTC documentation.
	VolumeID string `q:"volume_id"`
	ID       string `q:"id"`
	Limit    int    `q:"limit"`
	Offset   int    `q:"offset"`
}

func List(client *golangsdk.ServiceClient, opts ListOpts) (*ListResponse, error) {
	url, err := golangsdk.NewURLBuilder().
		WithEndpoints("cloudsnapshots", "detail").
		WithQueryParams(&opts).Build()
	if err != nil {
		return nil, err
	}

	raw, err := client.Get(client.ServiceURL(url.String()), nil, nil)
	if err != nil {
		return nil, err
	}

	var res ListResponse
	err = extract.Into(raw.Body, &res)
	return &res, err
}

type ListResponse struct {
	Snapshots      []Snapshot `json:"snapshots"`
	Count          int        `json:"count"`
	SnapshotsLinks []Link     `json:"snapshots_links"`
}

type Link struct {
	Href string `json:"href"`
	Rel  string `json:"rel"`
}
