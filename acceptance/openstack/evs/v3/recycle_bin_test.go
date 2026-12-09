package v3

import (
	"errors"
	"os"
	"testing"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/clients"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/tools"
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
	client, err := clients.NewBlockStorageV3Client()
	th.AssertNoErr(t, err)
	original, err := recyclebin.GetPolicy(client)
	th.AssertNoErr(t, err)
	opts := recyclebin.UpdatePolicyOpts{
		Switch: pointerto.Bool(original.Switch), ThresholdTime: pointerto.Int(original.ThresholdTime), KeepTime: pointerto.Int(original.KeepTime),
	}
	updated, err := recyclebin.UpdatePolicy(client, opts)
	th.AssertNoErr(t, err)
	th.AssertDeepEquals(t, *original, *updated)
	got, err := recyclebin.GetPolicy(client)
	th.AssertNoErr(t, err)
	th.AssertDeepEquals(t, *original, *got)
}
