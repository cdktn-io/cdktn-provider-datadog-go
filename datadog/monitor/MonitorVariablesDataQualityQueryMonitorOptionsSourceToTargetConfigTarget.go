// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor


type MonitorVariablesDataQualityQueryMonitorOptionsSourceToTargetConfigTarget struct {
	// Identifier of the data entity to measure.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#entity_id Monitor#entity_id}
	EntityId *string `field:"required" json:"entityId" yaml:"entityId"`
	// Type of the data entity to measure.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#entity_type Monitor#entity_type}
	EntityType *string `field:"required" json:"entityType" yaml:"entityType"`
	// Custom SQL query used to compute the measure for this entity.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#custom_sql Monitor#custom_sql}
	CustomSql *string `field:"optional" json:"customSql" yaml:"customSql"`
	// Custom WHERE clause applied when computing the measure for this entity.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#custom_where Monitor#custom_where}
	CustomWhere *string `field:"optional" json:"customWhere" yaml:"customWhere"`
	// Columns to group results by when computing the measure for this entity.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#group_by_columns Monitor#group_by_columns}
	GroupByColumns *[]*string `field:"optional" json:"groupByColumns" yaml:"groupByColumns"`
}

