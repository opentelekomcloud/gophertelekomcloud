package v1

import (
	"testing"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/clients"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/tools"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/common/tags"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/rms/compliance"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
)

func TestAllPoliciesList(t *testing.T) {
	t.Skip("You are not authorized with rms:resources:list impossible to run within CI")
	client, err := clients.NewRMSClient()
	th.AssertNoErr(t, err)

	// Test ListAllPolicies
	policies, err := compliance.ListAllPolicies(client)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, true, len(policies) > 0)

	policy, err := compliance.GetPolicy(client, policies[0].ID)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, policy.PolicyType, "builtin")
}

func TestComplianceList(t *testing.T) {
	t.Skip("You are not authorized with rms:resources:list impossible to run within CI")
	client, err := clients.NewRMSClient()
	th.AssertNoErr(t, err)

	ruleName := tools.RandomString("rule-", 4)
	rule := createRule(t, client, ruleName)

	th.AssertNoErr(t, waitForRuleAvailable(client, 120, client.DomainID, rule.ID))

	// Use small limit to trigger pagination across existing resources
	limit := 100
	listOpts := compliance.ListAllComplianceOpts{
		DomainId: client.DomainID,
		PolicyId: rule.ID,
		Limit:    &limit,
	}

	allCompliance, err := compliance.ListAllRuleCompliance(client, listOpts)
	th.AssertNoErr(t, err)
	t.Logf("ListAllRuleCompliance returned %d results (limit=%d)", len(allCompliance), limit)

	// Test ListAllUserCompliance with small limit
	userComplianceOpts := compliance.ListAllUserComplianceOpts{
		DomainId: client.DomainID,
		Limit:    &limit,
	}

	userCompliance, err := compliance.ListAllUserCompliance(client, userComplianceOpts)
	th.AssertNoErr(t, err)
	t.Logf("ListAllUserCompliance returned %d results (limit=%d)", len(userCompliance), limit)

	// Test filtering by compliance_state
	compliantOpts := compliance.ListAllComplianceOpts{
		DomainId:        client.DomainID,
		PolicyId:        rule.ID,
		ComplianceState: "Compliant",
	}
	compliantStates, err := compliance.ListAllRuleCompliance(client, compliantOpts)
	th.AssertNoErr(t, err)
	for _, s := range compliantStates {
		th.AssertEquals(t, "Compliant", s.ComplianceState)
	}
	t.Logf("Compliant filter returned %d results", len(compliantStates))

	nonCompliantOpts := compliance.ListAllComplianceOpts{
		DomainId:        client.DomainID,
		PolicyId:        rule.ID,
		ComplianceState: "NonCompliant",
	}
	nonCompliantStates, err := compliance.ListAllRuleCompliance(client, nonCompliantOpts)
	th.AssertNoErr(t, err)
	for _, s := range nonCompliantStates {
		th.AssertEquals(t, "NonCompliant", s.ComplianceState)
	}
	t.Logf("NonCompliant filter returned %d results", len(nonCompliantStates))

	// Test filtering by resource_name
	if len(allCompliance) > 0 {
		targetName := allCompliance[0].ResourceName
		nameOpts := compliance.ListAllComplianceOpts{
			DomainId:     client.DomainID,
			PolicyId:     rule.ID,
			ResourceName: targetName,
		}
		nameStates, err := compliance.ListAllRuleCompliance(client, nameOpts)
		th.AssertNoErr(t, err)
		for _, s := range nameStates {
			th.AssertEquals(t, targetName, s.ResourceName)
		}
		t.Logf("ResourceName filter '%s' returned %d results", targetName, len(nameStates))

		// Test filtering by resource_id
		targetID := allCompliance[0].ResourceID
		idOpts := compliance.ListAllComplianceOpts{
			DomainId:   client.DomainID,
			PolicyId:   rule.ID,
			ResourceId: targetID,
		}
		idStates, err := compliance.ListAllRuleCompliance(client, idOpts)
		th.AssertNoErr(t, err)
		for _, s := range idStates {
			th.AssertEquals(t, targetID, s.ResourceID)
		}
		t.Logf("ResourceId filter '%s' returned %d results", targetID, len(idStates))
	}

	// Test ListResCompliance
	resComplianceOpts := compliance.ListResComplianceOpts{
		DomainId:   client.DomainID,
		ResourceId: "test_resource_id",
	}

	resCompliance, err := compliance.ListResCompliance(client, resComplianceOpts)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, true, len(resCompliance) >= 0)
}

func TestComplianceLifecycle(t *testing.T) {
	t.Skip("You are not authorized with rms:resources:list impossible to run within CI")
	client, err := clients.NewRMSClient()
	th.AssertNoErr(t, err)

	ruleName := tools.RandomString("rule-", 4)
	rule := createRule(t, client, ruleName)

	// Test GetRule
	retrievedRule, err := compliance.GetRule(client, client.DomainID, rule.ID)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, rule.ID, retrievedRule.ID)
	th.AssertDeepEquals(t, map[string]string{"muh": "kuh", "foo": "bar"}, tagsToMap(retrievedRule.Tags))

	// Test UpdateRule: PUT replaces the whole tag list
	updateOpts := compliance.UpdateRuleOpts{
		DomainId:             client.DomainID,
		PolicyAssignmentId:   rule.ID,
		PolicyDefinitionID:   "5f8d549bffeecc14f1fb522a",
		Name:                 ruleName + "-new",
		PolicyAssignmentType: "builtin",
		Parameters: map[string]compliance.PolicyParameter{
			"listOfAllowedFlavors": {
				Value: []string{"second"},
			},
		},
		Tags: &[]tags.ResourceTag{
			{Key: "muh", Value: "kuh-new"},
			{Key: "baz", Value: "qux"},
		},
	}

	updatedRule := updateRule(t, client, updateOpts, map[string]string{"muh": "kuh-new", "baz": "qux"})
	th.AssertEquals(t, ruleName+"-new", updatedRule.Name)

	// Test UpdateRule with empty tags removes them
	updateOpts.Tags = &[]tags.ResourceTag{}
	updateRule(t, client, updateOpts, map[string]string{})

	// Test UpdateRule without tags removes them too: PUT replaces the whole rule
	updateOpts.Tags = &[]tags.ResourceTag{{Key: "muh", Value: "kuh"}}
	updateRule(t, client, updateOpts, map[string]string{"muh": "kuh"})
	updateOpts.Tags = nil
	updateRule(t, client, updateOpts, map[string]string{})

	// Test DisableRule
	err = compliance.DisableRule(client, client.DomainID, rule.ID)
	th.AssertNoErr(t, err)
	th.AssertNoErr(t, waitForRuleAvailable(client, 20, client.DomainID, rule.ID))

	// Test EnableRule
	err = compliance.EnableRule(client, client.DomainID, rule.ID)
	th.AssertNoErr(t, err)
	th.AssertNoErr(t, waitForRuleAvailable(client, 20, client.DomainID, rule.ID))

	// Test RunEval
	err = compliance.RunEval(client, client.DomainID, rule.ID)
	th.AssertNoErr(t, err)
	th.AssertNoErr(t, waitForRuleAvailable(client, 20, client.DomainID, rule.ID))

	// Test ListRules
	listRulesOpts := compliance.ListRulesOpts{
		DomainId: client.DomainID,
	}

	rules, err := compliance.ListRules(client, listRulesOpts)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, true, len(rules) > 0)

	// Test GetPolicy
	// policy, err := compliance.GetPolicy(client, rule.PolicyDefinitionID)
	// th.AssertNoErr(t, err)
	// th.AssertEquals(t, rule.PolicyDefinitionID, policy.ID)
	//
	// // Test UpdateCompliance
	// updateComplianceOpts := compliance.UpdateComplianceOpts{
	// 	DomainId: client.DomainID,
	// 	PolicyResource: compliance.PolicyResource{
	// 		ResourceID:   "test_resource_id",
	// 		ResourceName: "TestResource",
	// 	},
	// 	TriggerType:          "resource",
	// 	ComplianceState:      "NonCompliant",
	// 	PolicyAssignmentID:   rule.ID,
	// 	PolicyAssignmentName: rule.Name,
	// 	EvaluationTime:       1667374060248,
	// 	EvaluationHash:       "89342b8f338165651991afb8bd471396",
	// }
	//
	// updatedCompliance, err := compliance.UpdateCompliance(client, updateComplianceOpts)
	// th.AssertNoErr(t, err)
	// th.AssertEquals(t, "Compliant", updatedCompliance.ComplianceState)
}

func createRule(t *testing.T, client *golangsdk.ServiceClient, name string) *compliance.PolicyRule {
	addOpts := compliance.AddRuleOpts{
		Name:                 name,
		DomainId:             client.DomainID,
		PolicyAssignmentType: "builtin",
		PolicyDefinitionID:   "5f8d549bffeecc14f1fb522a",
		Description:          "Test compliance rule",
		Parameters: map[string]compliance.PolicyParameter{
			"listOfAllowedFlavors": {
				Value: []string{"first"},
			},
		},
		Tags: []tags.ResourceTag{
			{Key: "muh", Value: "kuh"},
			{Key: "foo", Value: "bar"},
		},
	}

	rule, err := compliance.AddRule(client, addOpts)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, name, rule.Name)
	th.AssertDeepEquals(t, map[string]string{"muh": "kuh", "foo": "bar"}, tagsToMap(rule.Tags))

	t.Cleanup(func() {
		th.AssertNoErr(t, compliance.DisableRule(client, client.DomainID, rule.ID))
		th.AssertNoErr(t, compliance.Delete(client, client.DomainID, rule.ID))
	})

	return rule
}

func updateRule(t *testing.T, client *golangsdk.ServiceClient, opts compliance.UpdateRuleOpts, expectedTags map[string]string) *compliance.PolicyRule {
	updated, err := compliance.UpdateRule(client, opts)
	th.AssertNoErr(t, err)
	th.AssertNoErr(t, waitForRuleAvailable(client, 20, client.DomainID, opts.PolicyAssignmentId))

	rule, err := compliance.GetRule(client, client.DomainID, opts.PolicyAssignmentId)
	th.AssertNoErr(t, err)
	th.AssertDeepEquals(t, expectedTags, tagsToMap(rule.Tags))
	return updated
}

func tagsToMap(list []tags.ResourceTag) map[string]string {
	m := make(map[string]string, len(list))
	for _, tag := range list {
		m[tag.Key] = tag.Value
	}
	return m
}

func waitForRuleAvailable(client *golangsdk.ServiceClient, secs int, domainId, id string) error {
	return golangsdk.WaitFor(secs, func() (bool, error) {
		jobStatus, err := compliance.GetRuleStatus(client, domainId, id)
		if err != nil {
			return false, err
		}
		if jobStatus == nil {
			return false, nil
		}
		if jobStatus.State == "Succeeded" {
			return true, nil
		}
		return false, nil
	})
}
