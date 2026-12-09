package v3

import (
	"testing"

	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/clients"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/tools"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/evs/v3/recyclebin"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
)

func TestEVSv3RecycleBinPolicy(t *testing.T) {
	client, err := clients.NewBlockStorageV3Client()
	th.AssertNoErr(t, err)
	policy, err := recyclebin.GetPolicy(client)
	th.AssertNoErr(t, err)
	tools.PrintResource(t, policy)
}
