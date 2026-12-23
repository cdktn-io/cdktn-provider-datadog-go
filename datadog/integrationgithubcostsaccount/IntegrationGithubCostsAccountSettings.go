// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationgithubcostsaccount


type IntegrationGithubCostsAccountSettings struct {
	// Slug of the GitHub enterprise, as in `https://github.com/enterprises/<enterprise-name>`, or login of a GitHub organization, as in `https://github.com/<organization-name>`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_github_costs_account#enterprise_name IntegrationGithubCostsAccount#enterprise_name}
	EnterpriseName *string `field:"required" json:"enterpriseName" yaml:"enterpriseName"`
	// Comma-separated list of custom tags for this GitHub Costs account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_github_costs_account#tags IntegrationGithubCostsAccount#tags}
	Tags *string `field:"optional" json:"tags" yaml:"tags"`
}

