package flavors

import (
	"bytes"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
	"github.com/opentelekomcloud/gophertelekomcloud/pagination"
)

type ListOpts struct {
	ID     []string `q:"id"`
	Name   []string `q:"name"`
	Shared *bool    `q:"shared"`
	Type   []string `q:"type"`
}

func List(client *golangsdk.ServiceClient, opts ListOpts) ([]Flavor, error) {
	url, err := golangsdk.NewURLBuilder().WithEndpoints("flavors").WithQueryParams(&opts).Build()
	if err != nil {
		return nil, err
	}
	pages, err := pagination.Pager{
		Client:     client,
		InitialURL: client.ServiceURL(url.String()),
		CreatePage: func(r pagination.NewPageResult) pagination.NewPage {
			return FlavorPage{NewPageInfoBase: pagination.NewPageInfoBase{NewPageResult: r}}
		},
	}.NewAllPages()
	if err != nil {
		return nil, err
	}
	return ExtractFlavors(pages)
}

type FlavorPage struct {
	pagination.NewPageInfoBase
}

func ExtractFlavors(page pagination.NewPage) ([]Flavor, error) {
	var res []Flavor
	err := extract.IntoSlicePtr(bytes.NewReader(page.NewGetBody()), &res, "flavors")
	return res, err
}
