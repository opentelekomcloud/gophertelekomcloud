package subnetworkinterfaces

import (
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/build"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
)

type BatchCreateOpts struct {
	DryRun              bool               `json:"dry_run,omitempty"`
	Count               int                `json:"count" required:"true"`
	SubNetworkInterface BatchCreateOptions `json:"sub_network_interface" required:"true"`
}

type BatchCreateOptions struct {
	VirSubnetID         string               `json:"virsubnet_id" required:"true"`
	ParentID            string               `json:"parent_id" required:"true"`
	SecurityGroups      *[]string            `json:"security_groups,omitempty"`
	Description         string               `json:"description,omitempty"`
	IPv6Enable          *bool                `json:"ipv6_enable,omitempty"`
	ProjectID           string               `json:"project_id,omitempty"`
	AllowedAddressPairs []AllowedAddressPair `json:"allowed_address_pairs,omitempty"`
}

type BatchCreateResponse struct {
	RequestID            string                `json:"request_id"`
	SubNetworkInterfaces []SubNetworkInterface `json:"sub_network_interfaces"`
}

// BatchCreate returns a nil response on successful dry run.
func BatchCreate(client *golangsdk.ServiceClient, opts BatchCreateOpts) (*BatchCreateResponse, error) {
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
	raw, err := client.Post(client.ServiceURL("sub-network-interfaces", "batch-create"), b, nil, &golangsdk.RequestOpts{OkCodes: []int{status}})
	if err != nil {
		return nil, err
	}
	if opts.DryRun {
		return nil, raw.Body.Close()
	}
	var res BatchCreateResponse
	err = extract.Into(raw.Body, &res)
	return &res, err
}
