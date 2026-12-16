package trafficmirrorfilters

import (
	"bytes"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
	"github.com/opentelekomcloud/gophertelekomcloud/pagination"
)

type ListOpts struct {
	ID          []string `q:"id"`
	Name        []string `q:"name"`
	Description []string `q:"description"`
	Limit       *int     `q:"limit"`
	Marker      string   `q:"marker"`
}

// List returns all matching filters starting at Marker. Limit is the page size.
func List(client *golangsdk.ServiceClient, opts ListOpts) ([]TrafficMirrorFilter, error) {
	u, err := golangsdk.NewURLBuilder().WithEndpoints("traffic-mirror-filters").WithQueryParams(&opts).Build()
	if err != nil {
		return nil, err
	}
	pager := pagination.Pager{
		Client: client, InitialURL: client.ServiceURL(u.String()),
		CreatePage: func(r pagination.NewPageResult) pagination.NewPage {
			return pagination.NewPageInfoBase{NewPageResult: r}
		},
	}
	var result []TrafficMirrorFilter
	err = pager.NewEachPage(func(page pagination.NewPage) (bool, error) {
		var items []TrafficMirrorFilter
		if err := extract.IntoSlicePtr(bytes.NewReader(page.(pagination.NewPageInfoBase).Body), &items, "traffic_mirror_filters"); err != nil {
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
