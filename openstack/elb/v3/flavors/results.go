package flavors

import (
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
)

type Flavor struct {
	// Specifies the ID of the flavor.
	ID string `json:"id"`

	// Specifies the info of the flavor.
	Info FlavorInfo `json:"info"`

	// Specifies the name of the flavor.
	Name string `json:"name"`

	// Specifies whether shared.
	Shared bool `json:"shared"`

	// Specifies the type of the flavor.
	Type string `json:"type"`

	// Specifies whether sold out.
	SoldOut bool `json:"flavor_sold_out"`
}

type FlavorInfo struct {
	// Specifies the connection
	Connection int `json:"connection"`

	// Specifies the cps.
	Cps int `json:"cps"`

	// Specifies the qps
	Qps int `json:"qps"`

	// Specifies the https_cps
	HttpsCps int `json:"https_cps"`

	// Specifies the lcu
	Lcu int `json:"lcu"`

	// Specifies the bandwidth
	Bandwidth int `json:"bandwidth"`
}

type GetResult struct {
	golangsdk.Result
}

func (r GetResult) Extract() (*Flavor, error) {
	s := new(Flavor)
	err := r.ExtractIntoStructPtr(s, "flavor")
	if err != nil {
		return nil, err
	}
	return s, nil
}
