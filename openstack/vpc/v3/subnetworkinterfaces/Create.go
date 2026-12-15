package subnetworkinterfaces

import (
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/build"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
)

type CreateOpts struct {
	DryRun              bool          `json:"dry_run,omitempty"`
	SubNetworkInterface CreateOptions `json:"sub_network_interface" required:"true"`
}

type CreateOptions struct {
	VirSubnetID         string               `json:"virsubnet_id" required:"true"`
	ParentID            string               `json:"parent_id" required:"true"`
	VLANID              string               `json:"vlan_id,omitempty"`
	Description         string               `json:"description,omitempty"`
	IPv6Enable          *bool                `json:"ipv6_enable,omitempty"`
	PrivateIPAddress    string               `json:"private_ip_address,omitempty"`
	IPv6IPAddress       string               `json:"ipv6_ip_address,omitempty"`
	SecurityGroups      *[]string            `json:"security_groups,omitempty"`
	ProjectID           string               `json:"project_id,omitempty"`
	AllowedAddressPairs []AllowedAddressPair `json:"allowed_address_pairs,omitempty"`
}

// Create returns a nil response on successful dry run.
func Create(client *golangsdk.ServiceClient, opts CreateOpts) (*Response, error) {
	if err := build.ValidateTags(opts.SubNetworkInterface); err != nil {
		return nil, err
	}
	b, err := build.RequestBody(opts, "")
	if err != nil {
		return nil, err
	}
	status := 201
	if opts.DryRun {
		status = 202
	}
	raw, err := client.Post(client.ServiceURL("sub-network-interfaces"), b, nil, &golangsdk.RequestOpts{OkCodes: []int{status}})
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
