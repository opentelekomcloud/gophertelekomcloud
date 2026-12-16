package trafficmirrorfilters

import (
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/build"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
)

type CreateOpts struct {
	Name        string  `json:"name" required:"true"`
	Description *string `json:"description,omitempty"`
}

type Response struct {
	TrafficMirrorFilter TrafficMirrorFilter `json:"traffic_mirror_filter"`
	RequestID           string              `json:"request_id"`
}

func Create(client *golangsdk.ServiceClient, opts CreateOpts) (*Response, error) {
	b, err := build.RequestBody(opts, "traffic_mirror_filter")
	if err != nil {
		return nil, err
	}
	raw, err := client.Post(client.ServiceURL("traffic-mirror-filters"), b, nil, &golangsdk.RequestOpts{OkCodes: []int{201}})
	if err != nil {
		return nil, err
	}
	var res Response
	err = extract.Into(raw.Body, &res)
	return &res, err
}
