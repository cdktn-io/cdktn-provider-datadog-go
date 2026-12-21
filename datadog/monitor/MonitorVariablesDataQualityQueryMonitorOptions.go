// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor


type MonitorVariablesDataQualityQueryMonitorOptions struct {
	// Number of consecutive runs that must breach before a `data-jobs alert` job duration monitor alerts. Defaults to `1`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#consecutive_runs Monitor#consecutive_runs}
	ConsecutiveRuns *float64 `field:"optional" json:"consecutiveRuns" yaml:"consecutiveRuns"`
	// Crontab expression to override the default schedule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#crontab_override Monitor#crontab_override}
	CrontabOverride *string `field:"optional" json:"crontabOverride" yaml:"crontabOverride"`
	// Custom SQL query for the monitor.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#custom_sql Monitor#custom_sql}
	CustomSql *string `field:"optional" json:"customSql" yaml:"customSql"`
	// Custom WHERE clause for the query.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#custom_where Monitor#custom_where}
	CustomWhere *string `field:"optional" json:"customWhere" yaml:"customWhere"`
	// How a `data-jobs alert` job duration monitor detects a breach.
	//
	// Must match the `.detection()` call in the monitor query. Valid values are `static`, `anomaly`. Required for job duration monitors.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#detection_type Monitor#detection_type}
	DetectionType *string `field:"optional" json:"detectionType" yaml:"detectionType"`
	// Columns to group results by.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#group_by_columns Monitor#group_by_columns}
	GroupByColumns *[]*string `field:"optional" json:"groupByColumns" yaml:"groupByColumns"`
	// model_configuration block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#model_configuration Monitor#model_configuration}
	ModelConfiguration *MonitorVariablesDataQualityQueryMonitorOptionsModelConfiguration `field:"optional" json:"modelConfiguration" yaml:"modelConfiguration"`
	// Override for the model type. Valid values are `freshness`, `percentage`, `any`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#model_type_override Monitor#model_type_override}
	ModelTypeOverride *string `field:"optional" json:"modelTypeOverride" yaml:"modelTypeOverride"`
	// Sensitivity of the anomaly detection model, expressed as a multiplier on the width of the predicted bounds.
	//
	// Higher values widen the bounds and produce fewer alerts; lower values tighten them and produce more alerts. Defaults to `3.0`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#sensitivity Monitor#sensitivity}
	Sensitivity *float64 `field:"optional" json:"sensitivity" yaml:"sensitivity"`
	// source_to_target_config block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#source_to_target_config Monitor#source_to_target_config}
	SourceToTargetConfig *MonitorVariablesDataQualityQueryMonitorOptionsSourceToTargetConfig `field:"optional" json:"sourceToTargetConfig" yaml:"sourceToTargetConfig"`
}

