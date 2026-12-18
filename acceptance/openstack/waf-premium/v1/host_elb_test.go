package v1

import (
	"errors"
	"fmt"
	"os"
	"strings"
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
	flavorsList, err := flavors.List(elbClient, flavors.ListOpts{Type: []string{"L7"}}).AllPages()
	th.AssertNoErr(t, err)
	l7Flavors, err := flavors.ExtractFlavors(flavorsList)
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
		th.AssertNoErr(t, err)
	}

	lb, err := loadbalancers.Create(elbClient, loadbalancers.CreateOpts{
		Name: tools.RandomString("sdk-waf-elb-", 8), VpcID: vpcID,
		VipSubnetCidrID: subnetID, ElbSubnetIDs: []string{networkID},
		AvailabilityZoneList: []string{az}, L7Flavor: l7Flavors[0].ID,
	})
	th.AssertNoErr(t, err)
	th.AssertNotEquals(t, "", lb.ID)
	t.Cleanup(func() {
		if err := waitForWafTestELB(elbClient, lb.ID); err != nil {
			t.Errorf("waiting before deleting test ELB %s: %v", lb.ID, err)
		}
		if err := loadbalancers.Delete(elbClient, lb.ID); err != nil {
			t.Errorf("deleting test ELB %s: %v", lb.ID, err)
			return
		}
		if err := waitForWafELBRemoval(func() error {
			_, err := loadbalancers.Get(elbClient, lb.ID)
			return err
		}); err != nil {
			t.Errorf("waiting for test ELB %s deletion: %v", lb.ID, err)
		}
	})
	th.AssertNoErr(t, waitForWafTestELB(elbClient, lb.ID))

	listener, err := listeners.Create(elbClient, listeners.CreateOpts{
		LoadbalancerID: lb.ID, Name: tools.RandomString("sdk-waf-listener-", 8),
		Protocol: "HTTP", ProtocolPort: 80,
	})
	th.AssertNoErr(t, err)
	th.AssertNotEquals(t, "", listener.ID)
	t.Cleanup(func() {
		if err := waitForWafTestELB(elbClient, lb.ID); err != nil {
			t.Errorf("waiting before deleting test listener %s: %v", listener.ID, err)
		}
		if err := listeners.Delete(elbClient, listener.ID); err != nil {
			t.Errorf("deleting test listener %s: %v", listener.ID, err)
			return
		}
		if err := waitForWafELBRemoval(func() error {
			_, err := listeners.Get(elbClient, listener.ID)
			return err
		}); err != nil {
			t.Errorf("waiting for test listener %s deletion: %v", listener.ID, err)
		}
	})
	th.AssertNoErr(t, waitForWafTestELB(elbClient, lb.ID))
	t.Logf("Waiting for HTTP listener %s on ELB %s", listener.ID, lb.ID)
	th.AssertNoErr(t, waitForWafTestListener(elbClient, listener.ID, lb.ID))

	const webTag = "test"
	for _, tc := range []struct {
		name       string
		prefix     string
		listenerID string
		port       int
	}{
		{name: "all listeners", prefix: "sdk-waf-tc01-", port: 0},
		{name: "specific listener", prefix: "sdk-waf-tc02-", listenerID: listener.ID, port: 80},
	} {
		if hostCleanupFailed {
			t.Fatal("previous website cleanup failed; stopping before creating another website")
		}
		t.Run(tc.name, func(t *testing.T) {
			hostname := strings.ToLower(tools.RandomString(tc.prefix, 8)) + ".example.com"
			t.Logf("Creating WAF website %s on ELB %s, listener=%q port=%d", hostname, lb.ID, tc.listenerID, tc.port)
			created, err := hosts.Create(client, hosts.CreateOpts{
				Hostname: hostname,
				Mode:     "elb-shared", LoadbalancerId: lb.ID,
				ListenerId: tc.listenerID, ProtocolPort: &tc.port,
				WebTag: webTag, Description: "SDK Cloud WAF acceptance",
			})
			if err != nil || created == nil || created.ID == "" {
				items, listErr := hosts.List(client, hosts.ListOpts{Hostname: hostname})
				hostCleanupFailed = listErr != nil || len(items) != 0
				t.Fatalf("cannot confirm creation of %s on ELB %s: %v; partial resource check: %d matches, error: %v", hostname, lb.ID, err, len(items), listErr)
			}
			t.Cleanup(func() {
				if err := hosts.Delete(client, created.ID, hosts.DeleteOpts{KeepPolicy: pointerto.Bool(false)}); err != nil {
					hostCleanupFailed = true
					t.Errorf("deleting test WAF website %s: %v", created.ID, err)
					return
				}
				if err := waitForWafELBRemoval(func() error {
					_, err := hosts.Get(client, created.ID)
					return err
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
			th.AssertEquals(t, webTag, actual.WebTag)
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

			updated, err := hosts.UpdateMetadata(client, created.ID, hosts.UpdateMetadataOpts{
				WebTag: webTag, Description: "Updated SDK Cloud WAF acceptance",
			})
			th.AssertNoErr(t, err)
			th.AssertEquals(t, lb.ID, updated.LoadbalancerId)
			th.AssertEquals(t, tc.listenerID, updated.ListenerId)
			th.AssertEquals(t, tc.port, updated.ProtocolPort)
			th.AssertEquals(t, "elb-shared", updated.Mode)
			th.AssertEquals(t, webTag, updated.WebTag)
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
	case -1: // Existing SDK convention; the reviewed OTC docs do not describe this subscription type.
		if len(subscription.Resources) != 0 {
			return nil, errors.New("cannot enable test billing with existing WAF resources")
		}
		activated, err := cloud.Enable(client, cloud.EnableOpts{
			ConsoleArea: "dt", EnterpriseProjectID: "0",
		})
		if err != nil {
			return nil, err
		}
		if activated.Type != 22 || len(activated.Resources) == 0 {
			return nil, errors.New("cannot identify activated WAF resources; check billing manually")
		}
		cleanup := func() error {
			if err := checkWafELBSubscription(client, activated); err != nil {
				return fmt.Errorf("cannot confirm test subscription ownership; manual cleanup required: %w", err)
			}
			if err := cloud.Disable(client, cloud.DeleteOpts{EnterpriseProjectID: "0"}); err != nil {
				return err
			}
			return checkWafELBSubscription(client, &subscription.EnablePostPaidResponse)
		}
		return cleanup, checkWafELBSubscription(client, activated)
	default:
		return nil, fmt.Errorf("cannot provision test Cloud WAF subscription over existing subscription type %d", subscription.Type)
	}
}

func checkWafELBSubscription(client *golangsdk.ServiceClient, expected *cloud.EnablePostPaidResponse) error {
	subscription, err := cloud.Get(client)
	if err != nil {
		return err
	}
	if subscription.Type != expected.Type {
		return fmt.Errorf("expected WAF subscription type %d, got %d", expected.Type, subscription.Type)
	}
	ids := make(map[string]bool, len(expected.Resources))
	for _, resource := range expected.Resources {
		if resource.ID == "" || ids[resource.ID] {
			return errors.New("missing or duplicate WAF resource ID")
		}
		ids[resource.ID] = true
	}
	for _, resource := range subscription.Resources {
		if !ids[resource.ID] {
			return errors.New("unexpected WAF subscription resource")
		}
		delete(ids, resource.ID)
	}
	if len(ids) != 0 {
		return errors.New("missing WAF subscription resources")
	}
	return nil
}

func waitForWafELBRemoval(get func() error) error {
	return golangsdk.WaitFor(600, func() (bool, error) {
		err := get()
		var notFound golangsdk.ErrDefault404
		if errors.As(err, &notFound) {
			return true, nil
		}
		return false, err
	})
}

func waitForWafTestListener(client *golangsdk.ServiceClient, id, lbID string) error {
	return golangsdk.WaitFor(120, func() (bool, error) {
		listener, err := listeners.Get(client, id)
		if err != nil {
			return false, err
		}
		if listener.ID != id || !listener.AdminStateUp || listener.Protocol != "HTTP" || listener.ProtocolPort != 80 {
			return false, nil
		}
		for _, lb := range listener.Loadbalancers {
			if lb.ID == lbID {
				return true, nil
			}
		}
		return false, nil
	})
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
