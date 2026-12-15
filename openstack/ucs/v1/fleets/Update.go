package fleets

import (
	"errors"
	"io"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/build"
)

type UpdateOpts struct {
	Description *string `json:"description" required:"true"`
}

func Update(client *golangsdk.ServiceClient, id string, opts UpdateOpts) error {
	b, err := build.RequestBody(opts, "")
	if err != nil {
		return err
	}

	raw, err := client.Put(client.ServiceURL("clustergroups", id, "description"), b, nil, &golangsdk.RequestOpts{
		OkCodes: []int{200},
	})
	if err != nil {
		return err
	}
	_, err = io.Copy(io.Discard, raw.Body)
	return errors.Join(err, raw.Body.Close())
}
