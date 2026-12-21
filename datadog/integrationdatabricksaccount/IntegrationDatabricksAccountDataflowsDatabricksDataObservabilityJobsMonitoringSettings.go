// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationdatabricksaccount


type IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettings struct {
	// ID of the Datadog API key the global init script uses to submit data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_databricks_account#dd_api_key_id IntegrationDatabricksAccount#dd_api_key_id}
	DdApiKeyId *string `field:"optional" json:"ddApiKeyId" yaml:"ddApiKeyId"`
	// Secret value of the Datadog API key identified by `dd_api_key_id`.
	//
	// Conflicts with `dd_api_key_secret_wo`. Prefer `dd_api_key_secret_wo`, which Terraform 1.11+ keeps out of state; this attribute is stored in Terraform state.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_databricks_account#dd_api_key_secret IntegrationDatabricksAccount#dd_api_key_secret}
	DdApiKeySecret *string `field:"optional" json:"ddApiKeySecret" yaml:"ddApiKeySecret"`
	// Secret value of the Datadog API key identified by `dd_api_key_id`.
	//
	// This write-only value is not stored in Terraform state. Requires Terraform 1.11+.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_databricks_account#dd_api_key_secret_wo IntegrationDatabricksAccount#dd_api_key_secret_wo}
	DdApiKeySecretWo *string `field:"optional" json:"ddApiKeySecretWo" yaml:"ddApiKeySecretWo"`
	// Version trigger for dd_api_key_secret_wo rotation. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_databricks_account#dd_api_key_secret_wo_version IntegrationDatabricksAccount#dd_api_key_secret_wo_version}
	DdApiKeySecretWoVersion *string `field:"optional" json:"ddApiKeySecretWoVersion" yaml:"ddApiKeySecretWoVersion"`
	// Whether Datadog installs and manages the Agent on your Databricks clusters through a global init script.
	//
	// The script does not apply to clusters in Standard access mode. When `false`, the Agent is installed manually.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_databricks_account#djm_global_init_script_enabled IntegrationDatabricksAccount#djm_global_init_script_enabled}
	DjmGlobalInitScriptEnabled interface{} `field:"optional" json:"djmGlobalInitScriptEnabled" yaml:"djmGlobalInitScriptEnabled"`
	// Whether GPU metrics are collected from your Databricks clusters.
	//
	// The Agent installed by the global init script performs the collection, so this requires the dataflow to be enabled with `djm_global_init_script_enabled` set to `true`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_databricks_account#script_gpum_enabled IntegrationDatabricksAccount#script_gpum_enabled}
	ScriptGpumEnabled interface{} `field:"optional" json:"scriptGpumEnabled" yaml:"scriptGpumEnabled"`
	// Whether driver and worker logs are collected from your Databricks clusters.
	//
	// The Agent installed by the global init script performs the collection, so this requires the dataflow to be enabled with `djm_global_init_script_enabled` set to `true`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_databricks_account#script_logs_enabled IntegrationDatabricksAccount#script_logs_enabled}
	ScriptLogsEnabled interface{} `field:"optional" json:"scriptLogsEnabled" yaml:"scriptLogsEnabled"`
	// Whether health and cost data is collected for jobs running on Serverless or SQL Warehouse compute.
	//
	// This compute has no clusters for the global init script to target, so collection reads the Databricks system tables and requires `system_tables_sql_warehouse_id`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_databricks_account#serverless_jobs_enabled IntegrationDatabricksAccount#serverless_jobs_enabled}
	ServerlessJobsEnabled interface{} `field:"optional" json:"serverlessJobsEnabled" yaml:"serverlessJobsEnabled"`
}

