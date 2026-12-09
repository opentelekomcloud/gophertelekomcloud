package recyclebin

import (
	"bytes"
	"net/url"
	"strconv"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
	"github.com/opentelekomcloud/gophertelekomcloud/pagination"
)

type ListOpts struct {
	Name             string `q:"name"`
	Status           string `q:"status"`
	Limit            int    `q:"limit"`
	AvailabilityZone string `q:"availability_zone"`
	ServiceType      string `q:"service_type"`
	Offset           int    `q:"offset"`
}

type VolumePage struct {
	pagination.NewPageInfoBase
	opts ListOpts
}

type VolumeList struct {
	Count   int      `json:"count"`
	Volumes []Volume `json:"volumes"`
}

func (p VolumePage) NewNextPageURL() (string, error) {
	var res VolumeList
	if err := extract.Into(bytes.NewReader(p.Body), &res); err != nil {
		return "", err
	}
	opts := p.opts
	offset := 0
	if value := p.URL.Query().Get("offset"); value != "" {
		var err error
		offset, err = strconv.Atoi(value)
		if err != nil {
			return "", err
		}
	}
	opts.Offset = offset + len(res.Volumes)
	if len(res.Volumes) == 0 || opts.Offset >= res.Count {
		return "", nil
	}
	next, err := golangsdk.NewURLBuilder().WithEndpoints().WithQueryParams(&opts).Build()
	if err != nil {
		return "", err
	}
	query, err := url.Parse(next.String())
	if err != nil {
		return "", err
	}
	return p.URL.ResolveReference(query).String(), nil
}

func List(client *golangsdk.ServiceClient, opts ListOpts) ([]Volume, error) {
	if opts.Limit == 0 {
		opts.Limit = 1000
	}
	u, err := golangsdk.NewURLBuilder().WithEndpoints("recycle-bin-volumes", "detail").WithQueryParams(&opts).Build()
	if err != nil {
		return nil, err
	}
	var volumes []Volume
	err = (pagination.Pager{
		Client: client, InitialURL: client.ServiceURL(u.String()),
		CreatePage: func(r pagination.NewPageResult) pagination.NewPage {
			return VolumePage{NewPageInfoBase: pagination.NewPageInfoBase{NewPageResult: r}, opts: opts}
		},
	}).NewEachPage(func(page pagination.NewPage) (bool, error) {
		var res VolumeList
		if err := extract.Into(bytes.NewReader(page.(VolumePage).Body), &res); err != nil {
			return false, err
		}
		volumes = append(volumes, res.Volumes...)
		return true, nil
	})
	if err != nil {
		return nil, err
	}
	return volumes, nil
}
