package subnetworkinterfaces

import (
	"bytes"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
	"github.com/opentelekomcloud/gophertelekomcloud/pagination"
)

type ListOpts struct {
	Limit            *int     `q:"limit"`
	Marker           string   `q:"marker"`
	ID               []string `q:"id"`
	Description      []string `q:"description"`
	VPCID            []string `q:"vpc_id"`
	VirSubnetID      []string `q:"virsubnet_id"`
	ParentID         []string `q:"parent_id"`
	PrivateIPAddress []string `q:"private_ip_address"`
	MACAddress       []string `q:"mac_address"`
	EnableEIP        *bool    `q:"enable_eip"`
	Scope            string   `q:"scope"`
	SecurityGroups   []string `q:"security_groups"`
	ParentDeviceID   []string `q:"parent_device_id"`
	VLANID           []int    `q:"vlan_id"`
	State            []string `q:"state"`
	IPv6IPAddress    []string `q:"ipv6_ip_address"`
	InstanceID       []string `q:"instance_id"`
	InstanceType     []string `q:"instance_type"`
}

// List returns all matching interfaces starting at Marker. Limit is the page size.
func List(client *golangsdk.ServiceClient, opts ListOpts) ([]SubNetworkInterface, error) {
	u, err := golangsdk.NewURLBuilder().WithEndpoints("sub-network-interfaces").WithQueryParams(&opts).Build()
	if err != nil {
		return nil, err
	}
	pager := pagination.Pager{
		Client: client, InitialURL: client.ServiceURL(u.String()),
		CreatePage: func(r pagination.NewPageResult) pagination.NewPage {
			return pagination.NewPageInfoBase{NewPageResult: r}
		},
	}
	var result []SubNetworkInterface
	err = pager.NewEachPage(func(page pagination.NewPage) (bool, error) {
		var items []SubNetworkInterface
		if err := extract.IntoSlicePtr(bytes.NewReader(page.(pagination.NewPageInfoBase).Body), &items, "sub_network_interfaces"); err != nil {
			return false, err
		}
		result = append(result, items...)
		return true, nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
