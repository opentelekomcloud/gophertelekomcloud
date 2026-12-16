package trafficmirrorfilters

import golangsdk "github.com/opentelekomcloud/gophertelekomcloud"

// Delete removes a filter after its mirror sessions have been disassociated.
func Delete(client *golangsdk.ServiceClient, id string) error {
	raw, err := client.Delete(client.ServiceURL("traffic-mirror-filters", id), &golangsdk.RequestOpts{OkCodes: []int{204}})
	if err != nil {
		return err
	}
	return raw.Body.Close()
}
