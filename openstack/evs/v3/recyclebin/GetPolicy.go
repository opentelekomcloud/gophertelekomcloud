package recyclebin

import (
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
)

type Policy struct {
	Switch        bool `json:"switch"`
	ThresholdTime int  `json:"threshold_time"`
	KeepTime      int  `json:"keep_time"`
}

func GetPolicy(client *golangsdk.ServiceClient) (*Policy, error) {
	raw, err := client.Get(client.ServiceURL("recycle-bin-volumes", "policy"), nil, nil)
	if err != nil {
		return nil, err
	}
	var res Policy
	err = extract.Into(raw.Body, &res)
	return &res, err
}
