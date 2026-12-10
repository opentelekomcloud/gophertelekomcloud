package v1

import (
	"errors"
	"fmt"
	"os"
	"testing"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/clients"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/openstack"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/tools"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/common/pointerto"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/elb/v3/flavors"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/elb/v3/listeners"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/elb/v3/loadbalancers"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/waf-premium/v1/cloud"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/waf-premium/v1/hosts"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/waf-premium/v1/instances"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
)

func TestWafELBHostWorkflow(t *testing.T) {
	// ELB access must be approved by OTC support; this test can enable pay-per-use billing.
	if os.Getenv("OS_RUN_WAF_ELB") != "1" {
		t.Skip("set OS_RUN_WAF_ELB=1 to enable Cloud WAF billing if needed and provision an ELB")
	}
	testWafELBHostWorkflow(t, false)
}

func TestWafELBHostWithDedicatedInstanceWorkflow(t *testing.T) {
	if os.Getenv("OS_RUN_WAF_ELB_DEDICATED") != "1" {
		t.Skip("set OS_RUN_WAF_ELB_DEDICATED=1 to provision a billable dedicated WAF instance and an ELB")
	}
	testWafELBHostWorkflow(t, true)
}

func testWafELBHostWorkflow(t *testing.T, dedicated bool) {
	t.Helper()
	vpcID := os.Getenv("OS_VPC_ID")
	subnetID := os.Getenv("OS_SUBNET_ID")
	networkID := os.Getenv("OS_NETWORK_ID")
	az := os.Getenv("OS_AVAILABILITY_ZONE")
	if vpcID == "" || subnetID == "" || networkID == "" || az == "" {
		t.Fatal("OS_VPC_ID, OS_SUBNET_ID, OS_NETWORK_ID, OS_AVAILABILITY_ZONE are required")
	}
	region := os.Getenv("OS_REGION_NAME")
	if dedicated && region == "" {
		t.Fatal("OS_REGION_NAME is required for the dedicated-instance experiment")
	}
	client, err := clients.NewWafdV1Client()
	th.AssertNoErr(t, err)
	elbClient, err := clients.NewElbV3Client()
	th.AssertNoErr(t, err)
	l7Flavors, err := flavors.List(elbClient, flavors.ListOpts{Type: []string{"L7"}})
	th.AssertNoErr(t, err)
	if len(l7Flavors) == 0 {
		t.Fatal("no L7 ELB flavors available in the test region")
	}
	t.Logf("Using first L7 ELB flavor: %s (%s)", l7Flavors[0].ID, l7Flavors[0].Name)

	hostCleanupFailed := false
	if dedicated {
		instanceID, cleanupInstance, err := createWafELBDedicatedTestInstance(client, instances.CreateOpts{
			ChargeMode: 30, Region: region, AvailabilityZone: az, Architecture: "x86",
			InstanceName:  tools.RandomString("sdk-waf-elb-instance-", 8),
			Specification: "waf.instance.enterprise", Flavor: "s3.2xlarge.2",
			VpcId: vpcID, SubnetId: networkID, SecurityGroupsId: []string{openstack.DefaultSecurityGroup(t)},
			Count: 1, ResTenant: pointerto.Bool(true),
		})
		th.AssertNoErr(t, err)
		t.Cleanup(func() {
			if err := cleanupInstance(); err != nil {
				t.Errorf("deleting test dedicated WAF instance %s: %v", instanceID, err)
			}
		})
		t.Logf("Created test dedicated WAF instance: %s; Cloud WAF billing is left unchanged", instanceID)
		th.AssertNoErr(t, waitForInstanceToBeCreated(client, 600, instanceID))
	} else {
		cleanupSubscription, err := enableWafELBTestSubscription(client)
		th.AssertNoErr(t, err)
		if cleanupSubscription != nil {
			t.Log("Enabled test Cloud WAF pay-per-use subscription")
			t.Cleanup(func() {
				if hostCleanupFailed {
					t.Error("leaving test Cloud WAF subscription enabled because website cleanup failed; manual cleanup is required")
					return
				}
				if err := cleanupSubscription(); err != nil {
					t.Errorf("disabling test Cloud WAF subscription: %v", err)
				}
			})
		}
	}

	lb, err := loadbalancers.Create(elbClient, loadbalancers.CreateOpts{
		Name: tools.RandomString("sdk-waf-elb-", 8), VpcID: vpcID,
		VipSubnetCidrID: subnetID, ElbSubnetIDs: []string{networkID},
		AvailabilityZoneList: []string{az}, L7Flavor: l7Flavors[0].ID,
	})
	th.AssertNoErr(t, err)
	t.Cleanup(func() {
		if err := waitForWafTestELB(elbClient, lb.ID); err != nil {
			t.Errorf("waiting before deleting test ELB %s: %v", lb.ID, err)
		}
		if err := loadbalancers.Delete(elbClient, lb.ID); err != nil {
			t.Errorf("deleting test ELB %s: %v", lb.ID, err)
		}
	})
	th.AssertNoErr(t, waitForWafTestELB(elbClient, lb.ID))

	listener, err := listeners.Create(elbClient, listeners.CreateOpts{
		LoadbalancerID: lb.ID, Name: tools.RandomString("sdk-waf-listener-", 8),
		Protocol: "HTTP", ProtocolPort: 80,
	})
	th.AssertNoErr(t, err)
	t.Cleanup(func() {
		if err := waitForWafTestELB(elbClient, lb.ID); err != nil {
			t.Errorf("waiting before deleting test listener %s: %v", listener.ID, err)
		}
		if err := listeners.Delete(elbClient, listener.ID); err != nil {
			t.Errorf("deleting test listener %s: %v", listener.ID, err)
		}
	})
	th.AssertNoErr(t, waitForWafTestELB(elbClient, lb.ID))

	for _, tc := range []struct {
		name       string
		listenerID string
		port       int
	}{
		{name: "all listeners", port: 0},
		{name: "specific listener", listenerID: listener.ID, port: 80},
	} {
		t.Run(tc.name, func(t *testing.T) {
			created, err := hosts.Create(client, hosts.CreateOpts{
				Hostname: tools.RandomString("sdk-waf-", 8) + ".example.com",
				Mode:     "elb-shared", LoadbalancerId: lb.ID,
				ListenerId: tc.listenerID, ProtocolPort: &tc.port,
				WebTag: "SDK ELB test", Description: "SDK Cloud WAF acceptance",
			})
			th.AssertNoErr(t, err)
			t.Cleanup(func() {
				if err := hosts.Delete(client, created.ID, hosts.DeleteOpts{KeepPolicy: pointerto.Bool(false)}); err != nil {
					hostCleanupFailed = true
					t.Errorf("deleting test WAF website %s: %v", created.ID, err)
					return
				}
				if err := golangsdk.WaitFor(600, func() (bool, error) {
					_, err := hosts.Get(client, created.ID)
					var notFound golangsdk.ErrDefault404
					if errors.As(err, &notFound) {
						return true, nil
					}
					return false, err
				}); err != nil {
					hostCleanupFailed = true
					t.Errorf("waiting for test WAF website %s deletion: %v", created.ID, err)
				}
			})
			th.AssertEquals(t, lb.ID, created.LoadbalancerId)
			th.AssertEquals(t, tc.listenerID, created.ListenerId)
			th.AssertEquals(t, tc.port, created.ProtocolPort)
			th.AssertEquals(t, "elb-shared", created.Mode)

			actual, err := hosts.Get(client, created.ID)
			th.AssertNoErr(t, err)
			th.AssertEquals(t, created.ID, actual.ID)
			th.AssertEquals(t, lb.ID, actual.LoadbalancerId)
			th.AssertEquals(t, tc.listenerID, actual.ListenerId)
			th.AssertEquals(t, tc.port, actual.ProtocolPort)
			th.AssertEquals(t, "elb-shared", actual.Mode)
			th.AssertDeepEquals(t, created.PoolIds, actual.PoolIds)

			items, err := hosts.List(client, hosts.ListOpts{Hostname: actual.Hostname})
			th.AssertNoErr(t, err)
			found := false
			for _, item := range items {
				if item.ID == created.ID {
					found = true
					th.AssertEquals(t, lb.ID, item.LoadbalancerId)
					th.AssertEquals(t, tc.listenerID, item.ListenerId)
					th.AssertEquals(t, tc.port, item.ProtocolPort)
					th.AssertEquals(t, "elb-shared", item.Mode)
				}
			}
			if !found {
				t.Fatal("created ELB host missing from filtered list")
			}

			updated, err := hosts.Update(client, created.ID, hosts.UpdateOpts{
				WebTag: "Updated SDK ELB test", Description: "Updated SDK Cloud WAF acceptance",
				ProtectStatus: actual.ProtectStatus,
			})
			th.AssertNoErr(t, err)
			th.AssertEquals(t, lb.ID, updated.LoadbalancerId)
			th.AssertEquals(t, tc.listenerID, updated.ListenerId)
			th.AssertEquals(t, tc.port, updated.ProtocolPort)
			th.AssertEquals(t, "elb-shared", updated.Mode)
			th.AssertEquals(t, "Updated SDK ELB test", updated.WebTag)
			th.AssertEquals(t, "Updated SDK Cloud WAF acceptance", updated.Description)
		})
	}
}

func createWafELBDedicatedTestInstance(client *golangsdk.ServiceClient, opts instances.CreateOpts) (string, func() error, error) {
	created, err := instances.Create(client, opts)
	if err != nil {
		return "", nil, err
	}
	if len(created.Instances) != 1 || created.Instances[0].Id == "" {
		return "", nil, fmt.Errorf("expected one test dedicated WAF instance ID, got %+v", created.Instances)
	}
	instanceID := created.Instances[0].Id
	return instanceID, func() error {
		if err := instances.Delete(client, instanceID); err != nil {
			return err
		}
		return waitForInstanceToBeDeleted(client, 600, instanceID)
	}, nil
}

func enableWafELBTestSubscription(client *golangsdk.ServiceClient) (func() error, error) {
	subscription, err := cloud.Get(client)
	if err != nil {
		return nil, err
	}
	switch subscription.Type {
	case 22:
		return nil, nil
	case -1:
		_, err := cloud.Enable(client, cloud.EnableOpts{
			ConsoleArea: "dt", EnterpriseProjectID: "0",
		})
		if err != nil {
			return nil, err
		}
		return func() error {
			return cloud.Disable(client, cloud.DeleteOpts{EnterpriseProjectID: "0"})
		}, nil
	default:
		return nil, fmt.Errorf("cannot provision test Cloud WAF subscription over existing subscription type %d", subscription.Type)
	}
}

func waitForWafTestELB(client *golangsdk.ServiceClient, id string) error {
	return golangsdk.WaitFor(600, func() (bool, error) {
		lb, err := loadbalancers.Get(client, id)
		if err != nil {
			return false, err
		}
		if lb.ProvisioningStatus == "ERROR" {
			return false, fmt.Errorf("test ELB %s entered ERROR provisioning status", id)
		}
		return lb.ProvisioningStatus == "ACTIVE", nil
	})
}
