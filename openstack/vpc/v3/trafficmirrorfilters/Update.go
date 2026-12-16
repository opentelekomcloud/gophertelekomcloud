package trafficmirrorfilters

import (
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/build"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
)

type UpdateOpts struct {
	Name        string  `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

func Update(client *golangsdk.ServiceClient, id string, opts UpdateOpts) (*Response, error) {
	b, err := build.RequestBody(opts, "traffic_mirror_filter")
	if err != nil {
		return nil, err
	}
	raw, err := client.Put(client.ServiceURL("traffic-mirror-filters", id), b, nil, &golangsdk.RequestOpts{OkCodes: []int{200}})
	if err != nil {
		return nil, err
	}
	var res Response
	err = extract.Into(raw.Body, &res)
	return &res, err
}
