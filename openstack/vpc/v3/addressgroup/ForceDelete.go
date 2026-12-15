package addressgroup

import golangsdk "github.com/opentelekomcloud/gophertelekomcloud"

// ForceDelete deletes an IP address group and its associated security group and network ACL rules.
func ForceDelete(client *golangsdk.ServiceClient, groupID string) error {
	_, err := client.Delete(client.ServiceURL("address-groups", groupID, "force"), &golangsdk.RequestOpts{
		OkCodes: []int{204},
	})
	return err
}
