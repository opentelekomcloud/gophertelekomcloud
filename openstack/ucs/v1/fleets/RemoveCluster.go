package fleets

import (
	"errors"
	"io"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
)

// RemoveCluster removes a cluster from a fleet via POST /v1/clusters/{clusterID}/unjoin.
func RemoveCluster(client *golangsdk.ServiceClient, clusterID string) error {
	raw, err := client.Post(client.ServiceURL("clusters", clusterID, "unjoin"), nil, nil, &golangsdk.RequestOpts{
		OkCodes: []int{200},
	})
	if err != nil {
		return err
	}
	_, err = io.Copy(io.Discard, raw.Body)
	return errors.Join(err, raw.Body.Close())
}
