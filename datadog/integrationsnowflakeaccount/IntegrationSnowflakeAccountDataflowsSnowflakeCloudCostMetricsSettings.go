// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationsnowflakeaccount


type IntegrationSnowflakeAccountDataflowsSnowflakeCloudCostMetricsSettings struct {
	// Snowflake query tags ingested as a comma-separated list of tag names, so that cost data can be broken down by them in Cloud Cost Management.
	//
	// Value must match regular expression '^([a-zA-Z0-9_.-]+(,[a-zA-Z0-9_.-]+)*)?$'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_snowflake_account#query_tags IntegrationSnowflakeAccount#query_tags}
	QueryTags *string `field:"optional" json:"queryTags" yaml:"queryTags"`
}

