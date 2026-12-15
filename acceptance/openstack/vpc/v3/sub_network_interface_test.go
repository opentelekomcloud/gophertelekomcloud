package v3

import (
	"os"
	"testing"

	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/clients"
	sni "github.com/opentelekomcloud/gophertelekomcloud/openstack/vpc/v3/subnetworkinterfaces"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
)

func interfaceFixture(t *testing.T) (string, string) {
	t.Helper()
	parent, subnet := os.Getenv("OS_VPC_SNI_PARENT_ID"), os.Getenv("OS_VPC_SNI_VIRSUBNET_ID")
	if parent == "" || subnet == "" {
		t.Skip("set OS_VPC_SNI_PARENT_ID and OS_VPC_SNI_VIRSUBNET_ID for a dedicated compatible test interface and virtual subnet")
	}
	return parent, subnet
}

func TestVPCSubNetworkInterfaceBatchCreateDryRun(t *testing.T) {
	parent, subnet := interfaceFixture(t)
	client, err := clients.NewVPCV3Client()
	th.AssertNoErr(t, err)
	_, err = sni.BatchCreate(client, sni.BatchCreateOpts{DryRun: true, Count: 2, SubNetworkInterface: sni.BatchCreateOptions{ParentID: parent, VirSubnetID: subnet}})
	th.AssertNoErr(t, err)
}

func TestVPCSubNetworkInterfaceList(t *testing.T) {
	parent, subnet := interfaceFixture(t)
	client, err := clients.NewVPCV3Client()
	th.AssertNoErr(t, err)
	items, err := sni.List(client, sni.ListOpts{ParentID: []string{parent}, VirSubnetID: []string{subnet}})
	th.AssertNoErr(t, err)
	for _, item := range items {
		th.AssertEquals(t, parent, item.ParentID)
		th.AssertEquals(t, subnet, item.VirSubnetID)
	}
	if len(items) > 0 {
		got, err := sni.Get(client, items[0].ID)
		th.AssertNoErr(t, err)
		th.AssertEquals(t, items[0].ID, got.SubNetworkInterface.ID)
	}
}

func TestVPCSubNetworkInterfaceCount(t *testing.T) {
	client, err := clients.NewVPCV3Client()
	th.AssertNoErr(t, err)
	got, err := sni.Count(client)
	th.AssertNoErr(t, err)
	th.AssertNotEquals(t, "", got.RequestID)
	if got.SubNetworkInterfaces < 0 {
		t.Fatalf("negative interface count: %d", got.SubNetworkInterfaces)
	}
}

func TestVPCSubNetworkInterfaceLifecycle(t *testing.T) {
	if os.Getenv("OS_VPC_SNI_LIFECYCLE") != "1" {
		t.Skip("set OS_VPC_SNI_LIFECYCLE=1 to create and delete three supplementary interfaces")
	}
	parent, subnet := interfaceFixture(t)
	client, err := clients.NewVPCV3Client()
	th.AssertNoErr(t, err)
	cleanup := func(id string) {
		t.Cleanup(func() {
			th.AssertNoErr(t, sni.Delete(client, id))
		})
	}
	created, err := sni.Create(client, sni.CreateOpts{
		SubNetworkInterface: sni.CreateOptions{ParentID: parent, VirSubnetID: subnet},
	})
	th.AssertNoErr(t, err)
	id := created.SubNetworkInterface.ID
	th.AssertNotEquals(t, "", id)
	cleanup(id)

	description := "updated supplementary interface"
	opts := sni.UpdateOpts{DryRun: true, SubNetworkInterface: sni.UpdateOptions{Description: &description}}
	_, err = sni.Update(client, id, opts)
	th.AssertNoErr(t, err)
	opts.DryRun = false
	updated, err := sni.Update(client, id, opts)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, id, updated.SubNetworkInterface.ID)
	got, err := sni.Get(client, id)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, description, got.SubNetworkInterface.Description)

	batch, err := sni.BatchCreate(client, sni.BatchCreateOpts{
		Count: 2, SubNetworkInterface: sni.BatchCreateOptions{ParentID: parent, VirSubnetID: subnet},
	})
	th.AssertNoErr(t, err)
	ids := []string{id}
	for _, item := range batch.SubNetworkInterfaces {
		if item.ID != "" {
			cleanup(item.ID)
			ids = append(ids, item.ID)
		}
	}
	th.AssertEquals(t, 2, len(batch.SubNetworkInterfaces))
	th.AssertEquals(t, 3, len(ids))
	limit := 1
	list, err := sni.List(client, sni.ListOpts{ID: ids, Limit: &limit})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, len(ids), len(list))
	found := make(map[string]bool)
	for _, item := range list {
		found[item.ID] = true
	}
	for _, id := range ids {
		th.AssertEquals(t, true, found[id])
	}
	count, err := sni.Count(client)
	th.AssertNoErr(t, err)
	if count.SubNetworkInterfaces < len(ids) {
		t.Fatalf("expected at least %d interfaces, got %d", len(ids), count.SubNetworkInterfaces)
	}
}

func TestVPCSubNetworkInterfaceCreateDryRun(t *testing.T) {
	parent, subnet := interfaceFixture(t)
	client, err := clients.NewVPCV3Client()
	th.AssertNoErr(t, err)
	_, err = sni.Create(client, sni.CreateOpts{DryRun: true, SubNetworkInterface: sni.CreateOptions{ParentID: parent, VirSubnetID: subnet}})
	th.AssertNoErr(t, err)
}
