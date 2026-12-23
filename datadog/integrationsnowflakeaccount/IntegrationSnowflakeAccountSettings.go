// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationsnowflakeaccount


type IntegrationSnowflakeAccountSettings struct {
	// Identifier of the Snowflake account being monitored.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_snowflake_account#snowflake_account_identifier IntegrationSnowflakeAccount#snowflake_account_identifier}
	SnowflakeAccountIdentifier *string `field:"required" json:"snowflakeAccountIdentifier" yaml:"snowflakeAccountIdentifier"`
	// Snowflake user Datadog authenticates as.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_snowflake_account#username IntegrationSnowflakeAccount#username}
	Username *string `field:"required" json:"username" yaml:"username"`
}

