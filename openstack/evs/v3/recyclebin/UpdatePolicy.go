package recyclebin

import (
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/build"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
)

type UpdatePolicyOpts struct {
	Switch        *bool `json:"switch,omitempty"`
	ThresholdTime *int  `json:"threshold_time,omitempty"`
	KeepTime      *int  `json:"keep_time,omitempty"`
}

func UpdatePolicy(client *golangsdk.ServiceClient, opts UpdatePolicyOpts) (*Policy, error) {
	b, err := build.RequestBody(opts, "")
	if err != nil {
		return nil, err
	}
	raw, err := client.Put(client.ServiceURL("recycle-bin-volumes", "policy"), b, nil, &golangsdk.RequestOpts{OkCodes: []int{200}})
	if err != nil {
		return nil, err
	}
	var res Policy
	err = extract.Into(raw.Body, &res)
	return &res, err
}
