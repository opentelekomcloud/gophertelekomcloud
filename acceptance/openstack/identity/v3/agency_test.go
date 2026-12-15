package v3

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/clients"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/tools"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/identity/v3/agency"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/identity/v3/credentials"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAgencyLifecycle(t *testing.T) {
	if os.Getenv("OS_TENANT_ADMIN") == "" {
		t.Skip("Policy doesn't allow NewIdentityV3AdminClient() to be initialized.")
	}

	delegatedDomain := os.Getenv("OS_DELEGATED_DOMAIN")
	domainId := os.Getenv("OS_DOMAIN_ID")
	if delegatedDomain == "" {
		t.Skip("DelegatedDomain required to run this test")
	}

	client, err := clients.NewIdentityV30AdminClient()
	th.AssertNoErr(t, err)

	agencyName := tools.RandomString("test-acc-gopher-", 5)
	createOpts := agency.CreateOpts{
		Name:            agencyName,
		DomainID:        domainId,
		DelegatedDomain: delegatedDomain,
		Description:     "Test Agency",
		Duration:        "ONEDAY",
	}
	createdAgency, err := agency.Create(client, createOpts).Extract()
	th.AssertNoErr(t, err)
	t.Cleanup(func() {
		th.AssertNoErr(t, agency.Delete(client, createdAgency.ID).ExtractErr())
	})
	th.AssertEquals(t, "ONEDAY", createdAgency.Duration)

	getAgency, err := agency.Get(client, createdAgency.ID).Extract()
	th.AssertNoErr(t, err)
	th.AssertEquals(t, agencyName, getAgency.Name)
	th.AssertEquals(t, delegatedDomain, getAgency.DelegatedDomainName)
	th.AssertEquals(t, "Test Agency", getAgency.Description)
	th.AssertEquals(t, "ONEDAY", getAgency.Duration)

	updateOpts := agency.UpdateOpts{
		Description: "Test Agency by Gopher",
		Duration:    "90",
	}
	updatedAgency, err := agency.Update(client, createdAgency.ID, updateOpts).Extract()
	th.AssertNoErr(t, err)
	th.AssertEquals(t, "Test Agency by Gopher", updatedAgency.Description)
	th.AssertEquals(t, "90", updatedAgency.Duration)

	getUpdatedAgency, err := agency.Get(client, createdAgency.ID).Extract()
	th.AssertNoErr(t, err)
	th.AssertEquals(t, "90", getUpdatedAgency.Duration)

	_, err = agency.Update(client, createdAgency.ID, agency.UpdateOpts{
		Duration: "FOREVER",
	}).Extract()
	th.AssertNoErr(t, err)

	getUpdatedAgency, err = agency.Get(client, createdAgency.ID).Extract()
	th.AssertNoErr(t, err)
	th.AssertEquals(t, "FOREVER", getUpdatedAgency.Duration)
}

func TestTemporaryCredential(t *testing.T) {
	cloud, err := openstack.NewEnv("OS_").Cloud()
	if err != nil {
		t.Fatal(err)
	}
	if cloud.AuthType != "agency" || cloud.AuthInfo.AgencyName == "" || cloud.AuthInfo.DelegatedProject == "" {
		t.Skip("Agency authorization is not set up")
	}

	client, err := clients.NewIdentityV3Client()
	if err != nil {
		t.Fatalf("Unable to obtain an identity client: %v", err)
	}

	cred, err := credentials.CreateTemporary(client, credentials.CreateTemporaryOpts{
		Methods:  []string{"token"},
		Token:    client.Token(),
		Duration: 1800,
	}).Extract()
	require.NoError(t, err, "error creating temporary AK/SK")

	currentTime := time.Now()
	returnedTime, err := time.Parse(time.RFC3339Nano, cred.ExpiresAt)
	th.AssertNoErr(t, err)

	expiration := returnedTime.Sub(currentTime).Minutes()
	assert.Condition(t, func() bool {
		if expiration <= 30.0 {
			fmt.Println(expiration)
			return false
		}
		return true
	}, "returned time should be 30 min or more")

	assert.NotEmpty(t, cred.AccessKey)
	assert.NotEmpty(t, cred.SecretKey)
	assert.NotEmpty(t, cred.SecurityToken)
	assert.NotEmpty(t, cred.ExpiresAt)
}

func TestTemporaryCredentialAgency(t *testing.T) {
	cloud, err := openstack.NewEnv("OS_").Cloud()
	if err != nil {
		t.Fatal(err)
	}
	if cloud.AuthType != "agency" || cloud.AuthInfo.AgencyName == "" || cloud.AuthInfo.DelegatedProject == "" {
		t.Skip("Agency authorization is not set up")
	}

	client, err := clients.NewIdentityV3Client()
	if err != nil {
		t.Fatalf("Unable to obtain an identity client: %v", err)
	}

	cred, err := credentials.CreateTemporary(client, credentials.CreateTemporaryOpts{
		Methods:    []string{"assume_role"},
		Token:      client.Token(),
		Duration:   1800,
		AgencyName: cloud.AuthInfo.AgencyName,
		DomainID:   client.DomainID,
	}).Extract()
	require.NoError(t, err, "error creating temporary AK/SK")

	currentTime := time.Now()
	returnedTime, err := time.Parse(time.RFC3339Nano, cred.ExpiresAt)
	th.AssertNoErr(t, err)

	expiration := returnedTime.Sub(currentTime).Minutes()
	assert.Condition(t, func() bool {
		if expiration <= 30.0 {
			fmt.Println(expiration)
			return false
		}
		return true
	}, "returned time should be 30 min or more")

	assert.NotEmpty(t, cred.AccessKey)
	assert.NotEmpty(t, cred.SecretKey)
	assert.NotEmpty(t, cred.SecurityToken)
	assert.NotEmpty(t, cred.ExpiresAt)
}
