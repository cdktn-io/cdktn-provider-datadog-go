// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationsnowflakeaccount


type IntegrationSnowflakeAccountDataflows struct {
	// Account-level usage metrics read from the Snowflake `ACCOUNT_USAGE` schema, covering storage usage, credit consumption, and query activity.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#snowflake_account_usage_metrics IntegrationSnowflakeAccount#snowflake_account_usage_metrics}
	SnowflakeAccountUsageMetrics *IntegrationSnowflakeAccountDataflowsSnowflakeAccountUsageMetrics `field:"optional" json:"snowflakeAccountUsageMetrics" yaml:"snowflakeAccountUsageMetrics"`
	// Cost data aggregated from the Snowflake `ORGANIZATION_USAGE` schema.
	//
	// Requires [Cloud Cost Management](https://docs.datadoghq.com/cloud_cost_management/) to be set up for your organization, and the ORGANIZATION_BILLING_VIEWER database role on the Snowflake role; without both this dataflow collects no data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#snowflake_cloud_cost_metrics IntegrationSnowflakeAccount#snowflake_cloud_cost_metrics}
	SnowflakeCloudCostMetrics *IntegrationSnowflakeAccountDataflowsSnowflakeCloudCostMetrics `field:"optional" json:"snowflakeCloudCostMetrics" yaml:"snowflakeCloudCostMetrics"`
	// Data Observability, which collects lineage and data quality information from your Snowflake databases so you can explore how data flows and detect and resolve quality issues.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#snowflake_data_observability_quality_monitoring IntegrationSnowflakeAccount#snowflake_data_observability_quality_monitoring}
	SnowflakeDataObservabilityQualityMonitoring *IntegrationSnowflakeAccountDataflowsSnowflakeDataObservabilityQualityMonitoring `field:"optional" json:"snowflakeDataObservabilityQualityMonitoring" yaml:"snowflakeDataObservabilityQualityMonitoring"`
	// Records from your Snowflake event tables, used to monitor application behavior and identify issues.
	//
	// `enabled` turns the dataflow on and off as a whole, and the per-record-type toggles in `settings` select which kinds of record it collects while it is on. The Snowflake role needs usage granted on the database, the schema, and the event table itself; without those grants this dataflow collects no data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#snowflake_event_table_logs IntegrationSnowflakeAccount#snowflake_event_table_logs}
	SnowflakeEventTableLogs *IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogs `field:"optional" json:"snowflakeEventTableLogs" yaml:"snowflakeEventTableLogs"`
	// Organization-level usage metrics read from the Snowflake `ORGANIZATION_USAGE` schema, covering the credit consumption of every account in the organization and the history of data transferred out of Snowflake.
	//
	// Reading that schema requires the ORGADMIN role; without it this dataflow collects no data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#snowflake_organization_usage_metrics IntegrationSnowflakeAccount#snowflake_organization_usage_metrics}
	SnowflakeOrganizationUsageMetrics *IntegrationSnowflakeAccountDataflowsSnowflakeOrganizationUsageMetrics `field:"optional" json:"snowflakeOrganizationUsageMetrics" yaml:"snowflakeOrganizationUsageMetrics"`
	// Per-query logs that let you identify long-running, poorly performing, and expensive queries.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#snowflake_query_history_logs IntegrationSnowflakeAccount#snowflake_query_history_logs}
	SnowflakeQueryHistoryLogs *IntegrationSnowflakeAccountDataflowsSnowflakeQueryHistoryLogs `field:"optional" json:"snowflakeQueryHistoryLogs" yaml:"snowflakeQueryHistoryLogs"`
	// Security logs from the Snowflake `ACCOUNT_USAGE` schema, for analyzing the security of your Snowflake account and running threat detection with [Cloud SIEM](https://docs.datadoghq.com/security/cloud_siem/).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#snowflake_security_logs IntegrationSnowflakeAccount#snowflake_security_logs}
	SnowflakeSecurityLogs *IntegrationSnowflakeAccountDataflowsSnowflakeSecurityLogs `field:"optional" json:"snowflakeSecurityLogs" yaml:"snowflakeSecurityLogs"`
	// Execution logs for your scheduled Snowflake tasks, covering start time, end time, status, and any error message.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#snowflake_task_history_logs IntegrationSnowflakeAccount#snowflake_task_history_logs}
	SnowflakeTaskHistoryLogs *IntegrationSnowflakeAccountDataflowsSnowflakeTaskHistoryLogs `field:"optional" json:"snowflakeTaskHistoryLogs" yaml:"snowflakeTaskHistoryLogs"`
}

