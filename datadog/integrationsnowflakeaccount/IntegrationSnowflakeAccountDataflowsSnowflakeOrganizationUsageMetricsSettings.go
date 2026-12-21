// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationsnowflakeaccount


type IntegrationSnowflakeAccountDataflowsSnowflakeOrganizationUsageMetricsSettings struct {
	// The period each metric aggregates over.
	//
	// When `true`, metrics aggregate the past 24 hours on a rolling basis; when `false`, they aggregate the current day so far.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#organization_usage_metrics_aggregate_last_24h IntegrationSnowflakeAccount#organization_usage_metrics_aggregate_last_24h}
	OrganizationUsageMetricsAggregateLast24H interface{} `field:"optional" json:"organizationUsageMetricsAggregateLast24H" yaml:"organizationUsageMetricsAggregateLast24H"`
}

