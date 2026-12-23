// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationsnowflakeaccount


type IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettings struct {
	// Whether records with a `record_type` of `event` are collected.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_snowflake_account#event_table_events_enabled IntegrationSnowflakeAccount#event_table_events_enabled}
	EventTableEventsEnabled interface{} `field:"optional" json:"eventTableEventsEnabled" yaml:"eventTableEventsEnabled"`
	// Whether records with a `record_type` of `log` are collected.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_snowflake_account#event_table_logs_enabled IntegrationSnowflakeAccount#event_table_logs_enabled}
	EventTableLogsEnabled interface{} `field:"optional" json:"eventTableLogsEnabled" yaml:"eventTableLogsEnabled"`
	// How often event table records are collected, in minutes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_snowflake_account#event_table_logs_interval_min IntegrationSnowflakeAccount#event_table_logs_interval_min}
	EventTableLogsIntervalMin *float64 `field:"optional" json:"eventTableLogsIntervalMin" yaml:"eventTableLogsIntervalMin"`
	// Whether records with a `record_type` of `span_event` are collected.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_snowflake_account#event_table_span_events_enabled IntegrationSnowflakeAccount#event_table_span_events_enabled}
	EventTableSpanEventsEnabled interface{} `field:"optional" json:"eventTableSpanEventsEnabled" yaml:"eventTableSpanEventsEnabled"`
	// Whether records with a `record_type` of `span` are collected.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_snowflake_account#event_table_spans_enabled IntegrationSnowflakeAccount#event_table_spans_enabled}
	EventTableSpansEnabled interface{} `field:"optional" json:"eventTableSpansEnabled" yaml:"eventTableSpansEnabled"`
}

