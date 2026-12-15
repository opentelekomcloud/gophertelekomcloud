package v3

import (
	"strings"
	"testing"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/clients"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/openstack/cce"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/tools"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/cce/v3/clusters"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/networking/v1/subnets"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/vpc/v1/securitygroups"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
)

func TestClusterUpdateSecurityGroup(t *testing.T) {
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
	vpcClient, err := clients.NewVPCV1Client()
	th.AssertNoErr(t, err)
	group, err := securitygroups.Create(vpcClient, securitygroups.CreateOpts{
		Name: tools.RandomString("cce-update-sg-", 4),
	})
	th.AssertNoErr(t, err)
	t.Cleanup(func() {
		th.CheckNoErr(t, securitygroups.Delete(vpcClient, group.ID))
	})

	client, err := clients.NewCceV3Client()
	th.AssertNoErr(t, err)
	cluster, err := clusters.Create(client, clusters.CreateOpts{
		Kind:       "Cluster",
		ApiVersion: "v3",
		Metadata: clusters.CreateMetaData{
			Name: strings.ToLower(tools.RandomString("cce-update-sg-", 4)),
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

	_, err = clusters.Update(client, clusterID, clusters.UpdateOpts{
		Spec: clusters.UpdateSpec{
			HostNetwork: &clusters.UpdateHostNetworkSpec{SecurityGroupId: group.ID},
		},
	})
	th.AssertNoErr(t, err)
	th.AssertNoErr(t, golangsdk.WaitFor(10*60, func() (bool, error) {
		current, err := clusters.Get(client, clusterID)
		if err != nil {
			return false, err
		}
		th.AssertEquals(t, clusterID, current.Metadata.Id)
		return current.Spec.HostNetwork.SecurityGroupId == group.ID, nil
	}))
}
