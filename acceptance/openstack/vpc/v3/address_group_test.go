package v3

import (
	"testing"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/clients"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/tools"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/vpc/v3/addressgroup"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
)

func TestVPCAddressGroupV3ForceDelete(t *testing.T) {
	client, err := clients.NewVPCV3Client()
	th.AssertNoErr(t, err)

	group, err := addressgroup.Create(client, addressgroup.CreateOpts{
		AddressGroup: addressgroup.AddressGroupOptions{
			Name:      tools.RandomString("address-grp-force-", 8),
			IpVersion: 4,
			IpSet:     []string{"192.168.10.10"},
		},
	})
	th.AssertNoErr(t, err)
	th.AssertNotEquals(t, "", group.ID)
	deleted := false
	t.Cleanup(func() {
		if !deleted {
			err := addressgroup.Delete(client, group.ID)
			if _, missing := err.(golangsdk.ErrDefault404); !missing {
				th.AssertNoErr(t, err)
			}
		}
	})

	th.AssertNoErr(t, addressgroup.ForceDelete(client, group.ID))
	_, err = addressgroup.Get(client, group.ID)
	if _, ok := err.(golangsdk.ErrDefault404); !ok {
		t.Fatalf("expected HTTP 404 after force deletion, got %v", err)
	}
	deleted = true
}

func TestVPCAddressGroupV3Lifecycle(t *testing.T) {
	client, err := clients.NewVPCV3Client()
	th.AssertNoErr(t, err)

	name := tools.RandomString("address-grp-acc-", 3)

	addressGroup, err := addressgroup.Create(client, addressgroup.CreateOpts{
		AddressGroup: addressgroup.AddressGroupOptions{
			Name:        name,
			Description: "create-address-group",
			IpVersion:   4,
			IpSet:       []string{"192.168.10.10"},
		},
	})
	th.AssertNoErr(t, err)
	t.Cleanup(func() {
		th.AssertNoErr(t, addressgroup.Delete(client, addressGroup.ID))
	})

	updatedDescription := "updated-description"
	updatedName := name + "-updated"

	addressGroup, err = addressgroup.Update(client, addressGroup.ID, addressgroup.UpdateOpts{
		AddressGroup: addressgroup.UpdateAddressGroupOptions{
			Name:        updatedName,
			Description: updatedDescription,
			IpSet:       []string{"192.168.10.11"},
		},
	})
	th.AssertNoErr(t, err)

	updatedGroup, err := addressgroup.Get(client, addressGroup.ID)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, updatedName, updatedGroup.Name)
	th.AssertEquals(t, updatedDescription, updatedGroup.Description)

	addressGroupList, err := addressgroup.List(client, addressgroup.ListQueryParams{})
	th.AssertNoErr(t, err)
	th.AssertNotEquals(t, 0, len(addressGroupList.AddressGroups))
}

func TestVPCAddressGroupV3Lifecycle_IpExtraSet(t *testing.T) {
	client, err := clients.NewVPCV3Client()
	th.AssertNoErr(t, err)

	name := tools.RandomString("address-grp-acc-", 3)

	addressGroup, err := addressgroup.Create(client, addressgroup.CreateOpts{
		AddressGroup: addressgroup.AddressGroupOptions{
			Name:        name,
			Description: "create-address-group",
			IpVersion:   4,
			IpExtraSet: []addressgroup.IpExtraSetOption{
				{
					Ip:      "192.168.10.10",
					Remarks: "test",
				},
			},
		},
	})
	th.AssertNoErr(t, err)
	t.Cleanup(func() {
		th.AssertNoErr(t, addressgroup.Delete(client, addressGroup.ID))
	})
	th.AssertEquals(t, "192.168.10.10", addressGroup.IPExtraSet[0].IP)

	updatedDescription := "updated-description"
	updatedName := name + "-updated"

	addressGroup, err = addressgroup.Update(client, addressGroup.ID, addressgroup.UpdateOpts{
		AddressGroup: addressgroup.UpdateAddressGroupOptions{
			Name:        updatedName,
			Description: updatedDescription,
			IpExtraSet: []addressgroup.IpExtraSetOption{
				{
					Ip:      "192.168.10.11",
					Remarks: "test-updated",
				},
			},
		},
	})
	th.AssertNoErr(t, err)

	updatedGroup, err := addressgroup.Get(client, addressGroup.ID)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, updatedName, updatedGroup.Name)
	th.AssertEquals(t, updatedDescription, updatedGroup.Description)
	th.AssertEquals(t, "192.168.10.11", updatedGroup.IPExtraSet[0].IP)
	th.AssertEquals(t, "test-updated", updatedGroup.IPExtraSet[0].Remarks)

	addressGroupList, err := addressgroup.List(client, addressgroup.ListQueryParams{})
	th.AssertNoErr(t, err)
	th.AssertNotEquals(t, 0, len(addressGroupList.AddressGroups))
}
