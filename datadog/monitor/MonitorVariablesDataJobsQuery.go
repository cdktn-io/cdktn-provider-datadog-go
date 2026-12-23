// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor


type MonitorVariablesDataJobsQuery struct {
	// Filter expression used to select the jobs to monitor.
	//
	// A metric tag filter such as `job_name:smoke*` with the `metric` dialect, or an Aastra entity search such as ``search for databricks_job where `@team:data-eng` `` with the `aastra` dialect.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/monitor#jobs_query Monitor#jobs_query}
	JobsQuery *string `field:"required" json:"jobsQuery" yaml:"jobsQuery"`
	// The type of job being monitored.
	//
	// Valid values include `databricks.job`, `spark.application`, `airflow.dag`, `dbt.job`, `glue.job`, `adf.pipeline`. The `aastra` dialect also accepts `airflow.job`, `dbt.model`, `dbt.test`. Custom job types are supported with the `custom.ol.` prefix.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/monitor#job_type Monitor#job_type}
	JobType *string `field:"required" json:"jobType" yaml:"jobType"`
	// Name of the query for use in formulas. Must be `run_query`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/monitor#name Monitor#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Query dialect for data jobs queries. Valid values are `metric` and `aastra`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/monitor#query_dialect Monitor#query_dialect}
	QueryDialect *string `field:"required" json:"queryDialect" yaml:"queryDialect"`
	// monitor_options block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/monitor#monitor_options Monitor#monitor_options}
	MonitorOptions *MonitorVariablesDataJobsQueryMonitorOptions `field:"optional" json:"monitorOptions" yaml:"monitorOptions"`
	// Filter on individual runs, using metrics filter syntax, for example `env:prod`. Only supported with the `aastra` query dialect.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/monitor#run_filter Monitor#run_filter}
	RunFilter *string `field:"optional" json:"runFilter" yaml:"runFilter"`
}

