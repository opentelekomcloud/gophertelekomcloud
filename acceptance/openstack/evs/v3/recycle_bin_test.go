package v3

import (
	"errors"
	"fmt"
	"os"
	"testing"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/clients"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/tools"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/blockstorage/v2/volumes"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/common/pointerto"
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

func TestEVSv3RecycleBinGetMissing(t *testing.T) {
	client, err := clients.NewBlockStorageV3Client()
	th.AssertNoErr(t, err)
	_, err = recyclebin.Get(client, "00000000-0000-0000-0000-000000000000")
	assertMissingVolume(t, err)
}

func TestEVSv3RecycleBinRecoverMissing(t *testing.T) {
	client, err := clients.NewBlockStorageV3Client()
	th.AssertNoErr(t, err)
	// A synthetic nil UUID cannot identify an existing SDK-created disk.
	err = recyclebin.Recover(client, "00000000-0000-0000-0000-000000000000")
	assertMissingVolume(t, err)
}

func TestEVSv3RecycleBinDeleteMissing(t *testing.T) {
	client, err := clients.NewBlockStorageV3Client()
	th.AssertNoErr(t, err)
	// Never permanently delete a pre-existing disk to test this endpoint.
	err = recyclebin.Delete(client, "00000000-0000-0000-0000-000000000000")
	assertMissingVolume(t, err)
}

func TestEVSv3RecycleBinList(t *testing.T) {
	client, err := clients.NewBlockStorageV3Client()
	th.AssertNoErr(t, err)
	volumes, err := recyclebin.List(client, recyclebin.ListOpts{Limit: 1, ServiceType: "EVS"})
	th.AssertNoErr(t, err)
	tools.PrintResource(t, volumes)
	for _, volume := range volumes {
		got, err := recyclebin.Get(client, volume.ID)
		th.AssertNoErr(t, err)
		th.AssertEquals(t, volume.ID, got.ID)
	}
}

func assertMissingVolume(t *testing.T, err error) {
	t.Helper()
	var badRequest golangsdk.ErrDefault400
	var notFound golangsdk.ErrDefault404
	if !errors.As(err, &badRequest) && !errors.As(err, &notFound) {
		t.Fatalf("expected a missing-volume response, got %v", err)
	}
}

func TestEVSv3RecycleBinPolicyUpdate(t *testing.T) {
	if os.Getenv("OS_EVS_RECYCLE_BIN_POLICY_TEST") != "1" {
		t.Skip("Set OS_EVS_RECYCLE_BIN_POLICY_TEST=1 only in an isolated project to allow project-wide policy writes")
	}
	az := clients.EnvOS.GetEnv("AVAILABILITY_ZONE")
	if az == "" {
		t.Skip("OS_AVAILABILITY_ZONE is required to create the test disk")
	}
	client, err := clients.NewBlockStorageV3Client()
	th.AssertNoErr(t, err)
	original, err := recyclebin.GetPolicy(client)
	th.AssertNoErr(t, err)
	t.Cleanup(func() {
		restored, err := recyclebin.UpdatePolicy(client, recyclebin.UpdatePolicyOpts{
			Switch: pointerto.Bool(original.Switch), ThresholdTime: pointerto.Int(original.ThresholdTime), KeepTime: pointerto.Int(original.KeepTime),
		})
		th.AssertNoErr(t, err)
		th.AssertDeepEquals(t, *original, *restored)
	})
	volumeClient, err := clients.NewBlockStorageV2Client()
	th.AssertNoErr(t, err)
	disk, err := volumes.Create(volumeClient, volumes.CreateOpts{
		Name: tools.RandomString("sdk-recycle-bin-", 8), Size: 10, VolumeType: "SSD", AvailabilityZone: az,
	})
	th.AssertNoErr(t, err)
	t.Cleanup(func() {
		th.AssertNoErr(t, volumes.Delete(volumeClient, disk.ID, volumes.DeleteOpts{}))
		th.AssertNoErr(t, golangsdk.WaitFor(300, func() (bool, error) {
			_, err := volumes.Get(volumeClient, disk.ID)
			var notFound golangsdk.ErrDefault404
			if errors.As(err, &notFound) {
				return true, nil
			}
			return false, err
		}))
	})
	th.AssertNoErr(t, golangsdk.WaitFor(300, func() (bool, error) {
		got, err := volumes.Get(volumeClient, disk.ID)
		if err != nil {
			return false, err
		}
		if got.Status == "error" {
			return false, fmt.Errorf("test disk %s entered error status", disk.ID)
		}
		return got.Status == "available", nil
	}))
	// A new disk is younger than the one-day threshold and is deleted normally.
	expected := recyclebin.Policy{Switch: true, ThresholdTime: 1, KeepTime: 1}
	updated, err := recyclebin.UpdatePolicy(client, recyclebin.UpdatePolicyOpts{
		Switch: pointerto.Bool(expected.Switch), ThresholdTime: pointerto.Int(expected.ThresholdTime), KeepTime: pointerto.Int(expected.KeepTime),
	})
	th.AssertNoErr(t, err)
	th.AssertDeepEquals(t, expected, *updated)
	got, err := recyclebin.GetPolicy(client)
	th.AssertNoErr(t, err)
	th.AssertDeepEquals(t, expected, *got)
}
