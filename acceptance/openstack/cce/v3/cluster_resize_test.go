package v3

import (
	"fmt"
	"strings"
	"testing"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/clients"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/openstack/cce"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/tools"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/cce/v3/clusters"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/networking/v1/subnets"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
)

func TestClusterResize(t *testing.T) {
	t.Skip("not for CI")
	vpcID := clients.EnvOS.GetEnv("VPC_ID")
	if vpcID == "" {
		t.Skip("OS_VPC_ID is required for this test")
	}
	networkClient, err := clients.NewNetworkV1Client()
	th.AssertNoErr(t, err)
	subnetList, err := subnets.List(networkClient, subnets.ListOpts{VpcID: vpcID})
	th.AssertNoErr(t, err)
	if len(subnetList) == 0 {
		t.Skip("no subnets found in selected VPC")
	}
	client, err := clients.NewCceV3Client()
	th.AssertNoErr(t, err)
	cluster, err := clusters.Create(client, clusters.CreateOpts{
		Kind:       "Cluster",
		ApiVersion: "v3",
		Metadata: clusters.CreateMetaData{
			Name: strings.ToLower(tools.RandomString("cce-resize-", 4)),
		},
		Spec: clusters.Spec{
			Type:   "VirtualMachine",
			Flavor: "cce.s1.small",
			HostNetwork: clusters.HostNetworkSpec{
				VpcId:    vpcID,
				SubnetId: subnetList[0].NetworkID,
			},
			ContainerNetwork: clusters.ContainerNetworkSpec{Mode: "overlay_l2"},
			Authentication:   clusters.AuthenticationSpec{Mode: "rbac"},
		},
	})
	th.AssertNoErr(t, err)
	clusterID := cluster.Metadata.Id
	t.Cleanup(func() {
		cce.DeleteCluster(t, clusterID)
	})
	th.AssertNoErr(t, cce.WaitForClusterToActivate(client, clusterID, 30*60))

	const targetFlavor = "cce.s1.medium"
	job, err := clusters.Resize(client, clusterID, clusters.ResizeOpts{FlavorResize: targetFlavor})
	th.AssertNoErr(t, err)
	if job.JobID == "" {
		t.Fatal("resize returned an empty job ID")
	}
	th.AssertNoErr(t, golangsdk.WaitFor(30*60, func() (bool, error) {
		current, err := clusters.Get(client, clusterID)
		if err != nil {
			return false, err
		}
		th.AssertEquals(t, clusterID, current.Metadata.Id)
		if current.Status.Phase == "Unavailable" {
			return false, fmt.Errorf("cluster resize job %s failed: %s", job.JobID, current.Status.Reason)
		}
		return current.Status.Phase == "Available" && current.Spec.Flavor == targetFlavor, nil
	}))
}
