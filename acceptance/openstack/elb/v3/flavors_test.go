package v3

import (
	"testing"

	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/clients"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/elb/v3/flavors"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
)

func TestFlavorsList(t *testing.T) {
	client, err := clients.NewElbV3Client()
	th.AssertNoErr(t, err)

	listOpts := flavors.ListOpts{}
	flavorsList, err := flavors.List(client, listOpts)
	th.AssertNoErr(t, err)
	if len(flavorsList) == 0 {
		t.Fatal("no ELB flavors returned")
	}

	zeroFlavor, err := flavors.Get(client, flavorsList[0].ID).Extract()
	th.AssertNoErr(t, err)
	th.AssertDeepEquals(t, zeroFlavor, &flavorsList[0])
}
