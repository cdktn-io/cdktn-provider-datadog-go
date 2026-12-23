// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationdatabricksaccount


type IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoring struct {
	// Whether Datadog collects this data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_databricks_account#enabled IntegrationDatabricksAccount#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// Settings of the Data Jobs Monitoring dataflow.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_databricks_account#settings IntegrationDatabricksAccount#settings}
	Settings *IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettings `field:"optional" json:"settings" yaml:"settings"`
}

