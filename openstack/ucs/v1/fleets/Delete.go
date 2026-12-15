package fleets

import (
	"errors"
	"io"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
)

func Delete(client *golangsdk.ServiceClient, id string) error {
	raw, err := client.Delete(client.ServiceURL("clustergroups", id), &golangsdk.RequestOpts{
		OkCodes: []int{200},
	})
	if err != nil {
		return err
	}
	_, err = io.Copy(io.Discard, raw.Body)
	return errors.Join(err, raw.Body.Close())
}
