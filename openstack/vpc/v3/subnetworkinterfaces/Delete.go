package subnetworkinterfaces

import golangsdk "github.com/opentelekomcloud/gophertelekomcloud"

func Delete(client *golangsdk.ServiceClient, id string) error {
	raw, err := client.Delete(client.ServiceURL("sub-network-interfaces", id), &golangsdk.RequestOpts{
		OkCodes: []int{204},
	})
	if err != nil {
		return err
	}
	return raw.Body.Close()
}
