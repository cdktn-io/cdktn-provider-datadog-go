// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationsnowflakeaccount


type IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogs struct {
	// Whether Datadog collects this data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#enabled IntegrationSnowflakeAccount#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// Settings of the event table dataflow.
	//
	// Each record type is collected independently so that you can control ingestion costs, and every record type is ingested into Datadog as logs tagged with its `record_type`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#settings IntegrationSnowflakeAccount#settings}
	Settings *IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettings `field:"optional" json:"settings" yaml:"settings"`
}

