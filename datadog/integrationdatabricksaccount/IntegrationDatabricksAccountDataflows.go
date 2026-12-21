// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationdatabricksaccount


type IntegrationDatabricksAccountDataflows struct {
	// Cost data collected from your Databricks system tables. Requires [Cloud Cost Management](https://docs.datadoghq.com/cloud_cost_management/) to be set up for your organization.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_databricks_account#databricks_cloud_cost_metrics IntegrationDatabricksAccount#databricks_cloud_cost_metrics}
	DatabricksCloudCostMetrics *IntegrationDatabricksAccountDataflowsDatabricksCloudCostMetrics `field:"optional" json:"databricksCloudCostMetrics" yaml:"databricksCloudCostMetrics"`
	// Data Jobs Monitoring, which collects performance, reliability, and cost data for your Databricks jobs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_databricks_account#databricks_data_observability_jobs_monitoring IntegrationDatabricksAccount#databricks_data_observability_jobs_monitoring}
	DatabricksDataObservabilityJobsMonitoring *IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoring `field:"optional" json:"databricksDataObservabilityJobsMonitoring" yaml:"databricksDataObservabilityJobsMonitoring"`
	// Data Observability, which collects lineage and data quality information from your Databricks catalogs so you can explore how data flows and detect, resolve, and prevent quality issues.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_databricks_account#databricks_data_observability_quality_monitoring IntegrationDatabricksAccount#databricks_data_observability_quality_monitoring}
	DatabricksDataObservabilityQualityMonitoring *IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityQualityMonitoring `field:"optional" json:"databricksDataObservabilityQualityMonitoring" yaml:"databricksDataObservabilityQualityMonitoring"`
	// Health and usage metrics for your Databricks model serving endpoints.
	//
	// Not supported on accounts that authenticate with `private_action_runner`; on those accounts this dataflow collects no data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_databricks_account#databricks_model_serving_metrics IntegrationDatabricksAccount#databricks_model_serving_metrics}
	DatabricksModelServingMetrics *IntegrationDatabricksAccountDataflowsDatabricksModelServingMetrics `field:"optional" json:"databricksModelServingMetrics" yaml:"databricksModelServingMetrics"`
}

