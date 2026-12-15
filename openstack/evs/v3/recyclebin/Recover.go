package recyclebin

import golangsdk "github.com/opentelekomcloud/gophertelekomcloud"

func Recover(client *golangsdk.ServiceClient, volumeID string) error {
	_, err := client.Post(client.ServiceURL("recycle-bin-volumes", volumeID, "revert"), nil, nil, &golangsdk.RequestOpts{OkCodes: []int{204}})
	return err
}
