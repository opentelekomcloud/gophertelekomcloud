package subnetworkinterfaces

import (
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/build"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
)

type UpdateOpts struct {
	DryRun              bool          `json:"dry_run,omitempty"`
	SubNetworkInterface UpdateOptions `json:"sub_network_interface" required:"true"`
}

type UpdateOptions struct {
	Description         *string               `json:"description,omitempty"`
	SecurityGroups      *[]string             `json:"security_groups,omitempty"`
	AllowedAddressPairs *[]AllowedAddressPair `json:"allowed_address_pairs,omitempty"`
}

// Update returns a nil response on successful dry run.
func Update(client *golangsdk.ServiceClient, id string, opts UpdateOpts) (*Response, error) {
	b, err := build.RequestBody(opts, "")
	if err != nil {
		return nil, err
	}
	status := 200
	if opts.DryRun {
		status = 202
	}
	raw, err := client.Put(client.ServiceURL("sub-network-interfaces", id), b, nil, &golangsdk.RequestOpts{OkCodes: []int{status}})
	if err != nil {
		return nil, err
	}
	if opts.DryRun {
		return nil, raw.Body.Close()
	}
	var res Response
	err = extract.Into(raw.Body, &res)
	return &res, err
}
