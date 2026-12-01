package clusters

import (
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/build"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
)

type ResizeOpts struct {
	// Target cluster flavor. Only scale-out with an unchanged master-node count is supported.
	FlavorResize string             `json:"flavorResize" required:"true"`
	ExtendParam  *ResizeExtendParam `json:"extendParam,omitempty"`
}

type ResizeExtendParam struct {
	// Master-node specifications for a dedicated hybrid cluster.
	DecMasterFlavor string `json:"decMasterFlavor,omitempty"`
}

type ResizeResp struct {
	JobID string `json:"jobID"`
}

// Resize submits a cluster scale-out request and returns its asynchronous job ID.
func Resize(client *golangsdk.ServiceClient, clusterID string, opts ResizeOpts) (*ResizeResp, error) {
	b, err := build.RequestBody(opts, "")
	if err != nil {
		return nil, err
	}

	raw, err := client.Post(client.ServiceURL("clusters", clusterID, "operation", "resize"), b, nil, &golangsdk.RequestOpts{
		OkCodes: []int{201},
	})
	if err != nil {
		return nil, err
	}

	var res ResizeResp
	err = extract.Into(raw.Body, &res)
	return &res, err
}
