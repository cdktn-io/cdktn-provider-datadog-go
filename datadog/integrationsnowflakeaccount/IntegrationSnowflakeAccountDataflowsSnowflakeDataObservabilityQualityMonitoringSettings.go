// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationsnowflakeaccount


type IntegrationSnowflakeAccountDataflowsSnowflakeDataObservabilityQualityMonitoringSettings struct {
	// Cron expression setting how often Datadog crawls your Snowflake table metadata.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_snowflake_account#do_table_crawler_cron IntegrationSnowflakeAccount#do_table_crawler_cron}
	DoTableCrawlerCron *string `field:"optional" json:"doTableCrawlerCron" yaml:"doTableCrawlerCron"`
	// Whether metadata from the Snowflake `SNOWFLAKE` system database is included in Data Observability alongside your own databases.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_snowflake_account#sync_snowflake_system_database IntegrationSnowflakeAccount#sync_snowflake_system_database}
	SyncSnowflakeSystemDatabase interface{} `field:"optional" json:"syncSnowflakeSystemDatabase" yaml:"syncSnowflakeSystemDatabase"`
}

