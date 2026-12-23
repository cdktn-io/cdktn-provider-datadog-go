// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetGroupDefinitionWidgetSankeyDefinitionRequestRumRequestQuery struct {
	// The data source for the Sankey RUM query. Valid values are `rum`, `product_analytics`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#data_source Dashboard#data_source}
	DataSource *string `field:"required" json:"dataSource" yaml:"dataSource"`
	// The mode for the Sankey RUM query. Valid values are `source`, `target`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#mode Dashboard#mode}
	Mode *string `field:"required" json:"mode" yaml:"mode"`
	// The search query string.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#query_string Dashboard#query_string}
	QueryString *string `field:"required" json:"queryString" yaml:"queryString"`
	// audience_filters block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#audience_filters Dashboard#audience_filters}
	AudienceFilters *DashboardWidgetGroupDefinitionWidgetSankeyDefinitionRequestRumRequestQueryAudienceFilters `field:"optional" json:"audienceFilters" yaml:"audienceFilters"`
	// Entries per step.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#entries_per_step Dashboard#entries_per_step}
	EntriesPerStep *float64 `field:"optional" json:"entriesPerStep" yaml:"entriesPerStep"`
	// join_keys block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#join_keys Dashboard#join_keys}
	JoinKeys *DashboardWidgetGroupDefinitionWidgetSankeyDefinitionRequestRumRequestQueryJoinKeys `field:"optional" json:"joinKeys" yaml:"joinKeys"`
	// Number of steps.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#number_of_steps Dashboard#number_of_steps}
	NumberOfSteps *float64 `field:"optional" json:"numberOfSteps" yaml:"numberOfSteps"`
	// occurrence block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#occurrence Dashboard#occurrence}
	Occurrence *DashboardWidgetGroupDefinitionWidgetSankeyDefinitionRequestRumRequestQueryOccurrence `field:"optional" json:"occurrence" yaml:"occurrence"`
	// Source field.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#source Dashboard#source}
	Source *string `field:"optional" json:"source" yaml:"source"`
	// Subquery ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#subquery_id Dashboard#subquery_id}
	SubqueryId *string `field:"optional" json:"subqueryId" yaml:"subqueryId"`
	// Target field.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#target Dashboard#target}
	Target *string `field:"optional" json:"target" yaml:"target"`
}

