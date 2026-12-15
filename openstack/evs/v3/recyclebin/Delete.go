package recyclebin

import golangsdk "github.com/opentelekomcloud/gophertelekomcloud"

func Delete(client *golangsdk.ServiceClient, volumeID string) error {
	_, err := client.Delete(client.ServiceURL("recycle-bin-volumes", volumeID), &golangsdk.RequestOpts{OkCodes: []int{204}})
	return err
}
