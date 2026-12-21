// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationdatabricksaccount


type IntegrationDatabricksAccountAuthentication struct {
	// The bearer token authentication method configured on the account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_databricks_account#databricks_integration_account_bearer_token_auth IntegrationDatabricksAccount#databricks_integration_account_bearer_token_auth}
	DatabricksIntegrationAccountBearerTokenAuth *IntegrationDatabricksAccountAuthenticationDatabricksIntegrationAccountBearerTokenAuth `field:"optional" json:"databricksIntegrationAccountBearerTokenAuth" yaml:"databricksIntegrationAccountBearerTokenAuth"`
	// The Databricks OAuth authentication method and service principal configured on the account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_databricks_account#databricks_integration_account_o_auth_auth IntegrationDatabricksAccount#databricks_integration_account_o_auth_auth}
	DatabricksIntegrationAccountOAuthAuth *IntegrationDatabricksAccountAuthenticationDatabricksIntegrationAccountOAuthAuth `field:"optional" json:"databricksIntegrationAccountOAuthAuth" yaml:"databricksIntegrationAccountOAuthAuth"`
	// The Private Action Runner authentication method configured on the account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_databricks_account#databricks_integration_account_private_action_runner_auth IntegrationDatabricksAccount#databricks_integration_account_private_action_runner_auth}
	DatabricksIntegrationAccountPrivateActionRunnerAuth *IntegrationDatabricksAccountAuthenticationDatabricksIntegrationAccountPrivateActionRunnerAuth `field:"optional" json:"databricksIntegrationAccountPrivateActionRunnerAuth" yaml:"databricksIntegrationAccountPrivateActionRunnerAuth"`
}

