package v3

import (
	"testing"

	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/clients"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/tools"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/vpc/v3/trafficmirrorfilters"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
)

func TestVPCTrafficMirrorFilterLifecycle(t *testing.T) {
	client, err := clients.NewVPCV3Client()
	th.AssertNoErr(t, err)
	name := tools.RandomString("tmf-acc-", 12)
	description := "acceptance filter"
	t.Logf("Creating traffic mirror filter %s", name)
	created, err := trafficmirrorfilters.Create(client, trafficmirrorfilters.CreateOpts{Name: name, Description: &description})
	th.AssertNoErr(t, err)
	id := created.TrafficMirrorFilter.ID
	th.AssertNotEquals(t, "", id)
	t.Cleanup(func() {
		t.Logf("Deleting traffic mirror filter %s", id)
		th.AssertNoErr(t, trafficmirrorfilters.Delete(client, id))
	})
	th.AssertEquals(t, name, created.TrafficMirrorFilter.Name)
	th.AssertEquals(t, description, created.TrafficMirrorFilter.Description)
	t.Logf("Listing traffic mirror filters named %s", name)
	items, err := trafficmirrorfilters.List(client, trafficmirrorfilters.ListOpts{Name: []string{name}})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 1, len(items))
	th.AssertEquals(t, id, items[0].ID)

	newName := name + "-updated"
	empty := ""
	t.Logf("Renaming traffic mirror filter %s and clearing its description", id)
	updated, err := trafficmirrorfilters.Update(client, id, trafficmirrorfilters.UpdateOpts{Name: newName, Description: &empty})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, id, updated.TrafficMirrorFilter.ID)
	th.AssertEquals(t, newName, updated.TrafficMirrorFilter.Name)

	t.Logf("Reading traffic mirror filter %s", id)
	got, err := trafficmirrorfilters.Get(client, id)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, id, got.TrafficMirrorFilter.ID)
	th.AssertEquals(t, newName, got.TrafficMirrorFilter.Name)
	th.AssertEquals(t, "", got.TrafficMirrorFilter.Description)
}
