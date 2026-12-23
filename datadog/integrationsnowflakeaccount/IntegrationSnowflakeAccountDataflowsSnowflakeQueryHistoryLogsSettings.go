// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationsnowflakeaccount


type IntegrationSnowflakeAccountDataflowsSnowflakeQueryHistoryLogsSettings struct {
	// Whether query logs are joined with Snowflake access history, which adds the objects each query read and wrote so you can follow how data is used and where it came from.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_snowflake_account#join_query_history_with_access_history_enabled IntegrationSnowflakeAccount#join_query_history_with_access_history_enabled}
	JoinQueryHistoryWithAccessHistoryEnabled interface{} `field:"optional" json:"joinQueryHistoryWithAccessHistoryEnabled" yaml:"joinQueryHistoryWithAccessHistoryEnabled"`
	// How often query history logs are collected, in minutes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_snowflake_account#query_history_logs_interval_min IntegrationSnowflakeAccount#query_history_logs_interval_min}
	QueryHistoryLogsIntervalMin *float64 `field:"optional" json:"queryHistoryLogsIntervalMin" yaml:"queryHistoryLogsIntervalMin"`
}

