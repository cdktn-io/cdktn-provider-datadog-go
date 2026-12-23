// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaiusageandcostsaccount


type IntegrationOpenaiUsageAndCostsAccountSettings struct {
	// Comma-separated list of custom tags applied to the data collected for this account, for example `team:ai,env:prod`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_usage_and_costs_account#custom_tags IntegrationOpenaiUsageAndCostsAccount#custom_tags}
	CustomTags *string `field:"optional" json:"customTags" yaml:"customTags"`
}

