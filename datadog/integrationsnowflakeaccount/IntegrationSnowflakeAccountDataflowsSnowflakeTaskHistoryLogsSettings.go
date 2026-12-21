// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationsnowflakeaccount


type IntegrationSnowflakeAccountDataflowsSnowflakeTaskHistoryLogsSettings struct {
	// How often task history logs are collected, in minutes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#task_history_logs_interval_min IntegrationSnowflakeAccount#task_history_logs_interval_min}
	TaskHistoryLogsIntervalMin *float64 `field:"optional" json:"taskHistoryLogsIntervalMin" yaml:"taskHistoryLogsIntervalMin"`
}

