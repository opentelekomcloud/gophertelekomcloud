package subnetworkinterfaces

import (
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
)

type CountResponse struct {
	RequestID            string `json:"request_id"`
	SubNetworkInterfaces int    `json:"sub_network_interfaces"`
}

func Count(client *golangsdk.ServiceClient) (*CountResponse, error) {
	raw, err := client.Get(client.ServiceURL("sub-network-interfaces", "count"), nil, nil)
	if err != nil {
		return nil, err
	}
	var res CountResponse
	err = extract.Into(raw.Body, &res)
	return &res, err
}
