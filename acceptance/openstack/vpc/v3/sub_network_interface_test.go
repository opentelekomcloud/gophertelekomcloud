package v3

import (
	"fmt"
	"testing"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/clients"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/tools"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/compute/v2/flavors"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/compute/v2/servers"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/ims/v2/images"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/networking/v2/ports"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/vpc/v1/subnets"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/vpc/v1/vpcs"
	sni "github.com/opentelekomcloud/gophertelekomcloud/openstack/vpc/v3/subnetworkinterfaces"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
)

func interfaceSubnet(t *testing.T) (networkID, virSubnetID string) {
	t.Helper()
	client, err := clients.NewVPCV1Client()
	th.AssertNoErr(t, err)

	name := tools.RandomString("sni-acc-", 8)
	t.Logf("Creating VPC %s", name)
	vpc, err := vpcs.Create(client, vpcs.CreateOpts{Name: name, CIDR: "192.168.0.0/16"})
	th.AssertNoErr(t, err)
	th.AssertNotEquals(t, "", vpc.ID)
	t.Cleanup(func() {
		t.Logf("Deleting VPC %s", vpc.ID)
		th.AssertNoErr(t, vpcs.Delete(client, vpc.ID))
	})

	t.Logf("Creating subnet in VPC %s", vpc.ID)
	subnet, err := subnets.Create(client, subnets.CreateOpts{
		Name: name, VpcID: vpc.ID, CIDR: "192.168.20.0/24", GatewayIP: "192.168.20.1",
	})
	th.AssertNoErr(t, err)
	th.AssertNotEquals(t, "", subnet.ID)
	t.Cleanup(func() {
		t.Logf("Deleting subnet %s", subnet.ID)
		th.AssertNoErr(t, subnets.Delete(client, vpc.ID, subnet.ID))
		th.AssertNoErr(t, golangsdk.WaitFor(600, func() (bool, error) {
			_, err := subnets.Get(client, subnet.ID)
			if _, missing := err.(golangsdk.ErrDefault404); missing {
				return true, nil
			}
			return false, err
		}))
	})
	t.Logf("Waiting for subnet %s to become ACTIVE", subnet.ID)
	th.AssertNoErr(t, golangsdk.WaitFor(600, func() (bool, error) {
		current, err := subnets.Get(client, subnet.ID)
		if err != nil {
			return false, err
		}
		if current.Status == "ERROR" {
			return false, fmt.Errorf("subnet %s entered ERROR state", subnet.ID)
		}
		networkID = current.NetworkID
		return current.Status == "ACTIVE", nil
	}))
	th.AssertNotEquals(t, "", networkID)
	return networkID, subnet.ID
}

func dryRunInterfaceFixture(t *testing.T) (parentID, virSubnetID string) {
	t.Helper()
	network, err := clients.NewNetworkV2Client()
	th.AssertNoErr(t, err)
	networkID, subnetID := interfaceSubnet(t)
	t.Logf("Creating dry-run parent port on network %s", networkID)
	port, err := ports.Create(network, ports.CreateOpts{NetworkID: networkID, Name: tools.RandomString("sni-acc-", 8)}).Extract()
	th.AssertNoErr(t, err)
	th.AssertNotEquals(t, "", port.ID)
	t.Cleanup(func() {
		t.Logf("Deleting dry-run parent port %s", port.ID)
		th.AssertNoErr(t, ports.Delete(network, port.ID).ExtractErr())
	})
	return port.ID, subnetID
}

func interfaceFixture(t *testing.T) (parentID, virSubnetID string) {
	t.Helper()
	compute, err := clients.NewComputeV2Client()
	th.AssertNoErr(t, err)
	ims, err := clients.NewIMSV2Client()
	th.AssertNoErr(t, err)
	const flavorName = "s7n.large.2"
	t.Logf("Resolving ECS flavor %q (documented supplementary interface families: C7n, M7n, S7n)", flavorName)
	flavorID, err := flavors.IDFromName(compute, flavorName)
	th.AssertNoErr(t, err)
	imageOpts := images.ListImagesOpts{
		Name: "Standard_Debian_12_amd64_bios_latest", Visibility: "public", Status: "active",
	}
	t.Logf("Resolved flavor ID %s; querying IMS: name=%q visibility=%q status=%q", flavorID, imageOpts.Name, imageOpts.Visibility, imageOpts.Status)
	image, err := images.ListImages(ims, imageOpts)
	th.AssertNoErr(t, err)
	if len(image) != 1 {
		t.Fatalf("IMS lookup: expected one %s %s image named %q, got %d", imageOpts.Status, imageOpts.Visibility, imageOpts.Name, len(image))
	}
	t.Logf("Selected IMS image %s", image[0].Id)

	networkID, subnetID := interfaceSubnet(t)
	t.Logf("Creating ECS with flavor %s on network %s", flavorName, networkID)
	server, err := servers.Create(compute, servers.CreateOpts{
		Name: tools.RandomString("sni-acc-", 8), ImageRef: image[0].Id, FlavorRef: flavorID,
		Networks: []servers.Network{{UUID: networkID}},
	}).Extract()
	th.AssertNoErr(t, err)
	th.AssertNotEquals(t, "", server.ID)
	t.Cleanup(func() {
		t.Logf("Deleting ECS %s and waiting for removal", server.ID)
		th.AssertNoErr(t, servers.Delete(compute, server.ID).ExtractErr())
		th.AssertNoErr(t, golangsdk.WaitFor(1200, func() (bool, error) {
			_, err := servers.Get(compute, server.ID).Extract()
			if _, missing := err.(golangsdk.ErrDefault404); missing {
				return true, nil
			}
			return false, err
		}))
	})
	t.Logf("Waiting for ECS %s to become ACTIVE", server.ID)
	th.AssertNoErr(t, servers.WaitForStatus(compute, server.ID, "ACTIVE", 1200))
	t.Logf("Listing NICs of active ECS %s", server.ID)
	nics, err := servers.GetNICs(compute, server.ID).Extract()
	th.AssertNoErr(t, err)
	if len(nics) != 1 {
		t.Fatalf("ECS %s: expected one attached NIC, got %d", server.ID, len(nics))
	}
	t.Logf("ECS %s: parent port=%s network=%s state=%s", server.ID, nics[0].PortID, nics[0].NetID, nics[0].PortState)
	th.AssertEquals(t, networkID, nics[0].NetID)
	th.AssertNotEquals(t, "", nics[0].PortID)
	return nics[0].PortID, subnetID
}

func TestVPCSubNetworkInterfaceBatchCreateDryRun(t *testing.T) {
	client, err := clients.NewVPCV3Client()
	th.AssertNoErr(t, err)
	parent, subnet := dryRunInterfaceFixture(t)
	_, err = sni.BatchCreate(client, sni.BatchCreateOpts{DryRun: true, Count: 2, SubNetworkInterface: sni.BatchCreateOptions{ParentID: parent, VirSubnetID: subnet}})
	th.AssertNoErr(t, err)
}

func createTestInterface(t *testing.T, client *golangsdk.ServiceClient, parent, subnet string) string {
	t.Helper()
	t.Logf("Creating supplementary interface: parent_id=%s virsubnet_id=%s", parent, subnet)
	created, err := sni.Create(client, sni.CreateOpts{
		SubNetworkInterface: sni.CreateOptions{ParentID: parent, VirSubnetID: subnet},
	})
	th.AssertNoErr(t, err)
	id := created.SubNetworkInterface.ID
	th.AssertNotEquals(t, "", id)
	t.Cleanup(func() {
		t.Logf("Deleting supplementary interface %s", id)
		th.AssertNoErr(t, sni.Delete(client, id))
	})
	return id
}

func TestVPCSubNetworkInterfaceList(t *testing.T) {
	client, err := clients.NewVPCV3Client()
	th.AssertNoErr(t, err)
	parent, subnet := interfaceFixture(t)
	id := createTestInterface(t, client, parent, subnet)
	t.Logf("Listing supplementary interfaces for parent %s and subnet %s; expecting %s", parent, subnet, id)
	items, err := sni.List(client, sni.ListOpts{ParentID: []string{parent}, VirSubnetID: []string{subnet}})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 1, len(items))
	th.AssertEquals(t, id, items[0].ID)
	th.AssertEquals(t, parent, items[0].ParentID)
	th.AssertEquals(t, subnet, items[0].VirSubnetID)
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
	client, err := clients.NewVPCV3Client()
	th.AssertNoErr(t, err)
	parent, subnet := interfaceFixture(t)
	id := createTestInterface(t, client, parent, subnet)

	description := "updated supplementary interface"
	opts := sni.UpdateOpts{DryRun: true, SubNetworkInterface: sni.UpdateOptions{Description: &description}}
	t.Logf("Checking update of supplementary interface %s (dry run)", id)
	_, err = sni.Update(client, id, opts)
	th.AssertNoErr(t, err)
	opts.DryRun = false
	t.Logf("Updating supplementary interface %s", id)
	updated, err := sni.Update(client, id, opts)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, id, updated.SubNetworkInterface.ID)
	t.Logf("Reading back supplementary interface %s", id)
	got, err := sni.Get(client, id)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, description, got.SubNetworkInterface.Description)

	t.Logf("Creating two supplementary interfaces: parent_id=%s virsubnet_id=%s", parent, subnet)
	batch, err := sni.BatchCreate(client, sni.BatchCreateOpts{
		Count: 2, SubNetworkInterface: sni.BatchCreateOptions{ParentID: parent, VirSubnetID: subnet},
	})
	th.AssertNoErr(t, err)
	ids := []string{id}
	for _, item := range batch.SubNetworkInterfaces {
		if batchID := item.ID; batchID != "" {
			t.Cleanup(func() {
				t.Logf("Deleting supplementary interface %s", batchID)
				th.AssertNoErr(t, sni.Delete(client, batchID))
			})
			ids = append(ids, batchID)
		}
	}
	th.AssertEquals(t, 2, len(batch.SubNetworkInterfaces))
	th.AssertEquals(t, 3, len(ids))
	limit := 1
	t.Logf("Listing supplementary interfaces %v with page size %d", ids, limit)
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
	t.Logf("Counting supplementary interfaces; expecting at least %d", len(ids))
	count, err := sni.Count(client)
	th.AssertNoErr(t, err)
	if count.SubNetworkInterfaces < len(ids) {
		t.Fatalf("expected at least %d interfaces, got %d", len(ids), count.SubNetworkInterfaces)
	}
}

func TestVPCSubNetworkInterfaceCreateDryRun(t *testing.T) {
	client, err := clients.NewVPCV3Client()
	th.AssertNoErr(t, err)
	parent, subnet := dryRunInterfaceFixture(t)
	_, err = sni.Create(client, sni.CreateOpts{DryRun: true, SubNetworkInterface: sni.CreateOptions{ParentID: parent, VirSubnetID: subnet}})
	th.AssertNoErr(t, err)
}
