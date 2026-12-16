package trafficmirrorfilters

import (
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
)

func Get(client *golangsdk.ServiceClient, id string) (*Response, error) {
	raw, err := client.Get(client.ServiceURL("traffic-mirror-filters", id), nil, &golangsdk.RequestOpts{OkCodes: []int{200}})
	if err != nil {
		return nil, err
	}
	var res Response
	err = extract.Into(raw.Body, &res)
	return &res, err
}
