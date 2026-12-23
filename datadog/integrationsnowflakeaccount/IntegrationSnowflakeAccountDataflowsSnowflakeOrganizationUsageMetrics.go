// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationsnowflakeaccount


type IntegrationSnowflakeAccountDataflowsSnowflakeOrganizationUsageMetrics struct {
	// Whether Datadog collects this data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_snowflake_account#enabled IntegrationSnowflakeAccount#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// Settings of the organization usage metrics dataflow.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_snowflake_account#settings IntegrationSnowflakeAccount#settings}
	Settings *IntegrationSnowflakeAccountDataflowsSnowflakeOrganizationUsageMetricsSettings `field:"optional" json:"settings" yaml:"settings"`
}

