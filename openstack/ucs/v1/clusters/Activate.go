package clusters

import (
	"errors"
	"io"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
)

func Activate(client *golangsdk.ServiceClient, id string) error {
	raw, err := client.Put(client.ServiceURL("clusters", id, "activation"), nil, nil, &golangsdk.RequestOpts{
		OkCodes: []int{200},
	})
	if err != nil {
		return err
	}
	_, err = io.Copy(io.Discard, raw.Body)
	return errors.Join(err, raw.Body.Close())
}
