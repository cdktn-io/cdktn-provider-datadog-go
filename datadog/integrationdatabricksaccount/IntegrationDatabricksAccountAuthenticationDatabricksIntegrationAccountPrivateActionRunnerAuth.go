// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationdatabricksaccount


type IntegrationDatabricksAccountAuthenticationDatabricksIntegrationAccountPrivateActionRunnerAuth struct {
	// Unique identifier of the Private Action Runner connection holding the credentials.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_databricks_account#connection_id IntegrationDatabricksAccount#connection_id}
	ConnectionId *string `field:"required" json:"connectionId" yaml:"connectionId"`
	// Unique identifier of the user the Private Action Runner connection belongs to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_databricks_account#user_uuid IntegrationDatabricksAccount#user_uuid}
	UserUuid *string `field:"required" json:"userUuid" yaml:"userUuid"`
	// The authentication method type. Valid values are `private_action_runner`. Defaults to `"private_action_runner"`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_databricks_account#auth_type IntegrationDatabricksAccount#auth_type}
	AuthType *string `field:"optional" json:"authType" yaml:"authType"`
	// Path of the credential inside the secret backend configured on the runner.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_databricks_account#secret_path IntegrationDatabricksAccount#secret_path}
	SecretPath *string `field:"optional" json:"secretPath" yaml:"secretPath"`
}

