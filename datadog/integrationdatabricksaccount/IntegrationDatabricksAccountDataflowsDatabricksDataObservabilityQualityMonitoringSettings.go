// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationdatabricksaccount


type IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityQualityMonitoringSettings struct {
	// Cron expression setting how often Datadog connects to your Databricks warehouse to collect metadata.
	//
	// Currently, only hourly (`0 * * * *`) and daily (`0 0 * * *`) are supported.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_databricks_account#do_crawlers_cron IntegrationDatabricksAccount#do_crawlers_cron}
	DoCrawlersCron *string `field:"optional" json:"doCrawlersCron" yaml:"doCrawlersCron"`
	// Whether metadata from the Databricks `system` catalog is included in Data Observability alongside your data catalogs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_databricks_account#sync_system_catalog IntegrationDatabricksAccount#sync_system_catalog}
	SyncSystemCatalog interface{} `field:"optional" json:"syncSystemCatalog" yaml:"syncSystemCatalog"`
}

