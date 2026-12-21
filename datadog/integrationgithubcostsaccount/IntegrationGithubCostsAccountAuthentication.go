// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationgithubcostsaccount


type IntegrationGithubCostsAccountAuthentication struct {
	// The bearer token authentication method configured on the account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_github_costs_account#git_hub_costs_integration_account_bearer_token_auth IntegrationGithubCostsAccount#git_hub_costs_integration_account_bearer_token_auth}
	GitHubCostsIntegrationAccountBearerTokenAuth *IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuth `field:"optional" json:"gitHubCostsIntegrationAccountBearerTokenAuth" yaml:"gitHubCostsIntegrationAccountBearerTokenAuth"`
}

