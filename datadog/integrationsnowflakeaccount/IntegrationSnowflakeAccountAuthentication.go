// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationsnowflakeaccount


type IntegrationSnowflakeAccountAuthentication struct {
	// The RSA key pair authentication method configured on the account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#snowflake_integration_account_private_key_auth IntegrationSnowflakeAccount#snowflake_integration_account_private_key_auth}
	SnowflakeIntegrationAccountPrivateKeyAuth *IntegrationSnowflakeAccountAuthenticationSnowflakeIntegrationAccountPrivateKeyAuth `field:"optional" json:"snowflakeIntegrationAccountPrivateKeyAuth" yaml:"snowflakeIntegrationAccountPrivateKeyAuth"`
}

