// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetGroupDefinitionWidgetProductAnalyticsFunnelDefinitionRequestQuery struct {
	// Data source for Product Analytics funnel queries. Valid values are `product_analytics_journey`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#data_source Dashboard#data_source}
	DataSource *string `field:"required" json:"dataSource" yaml:"dataSource"`
	// search block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#search Dashboard#search}
	Search *DashboardWidgetGroupDefinitionWidgetProductAnalyticsFunnelDefinitionRequestQuerySearch `field:"required" json:"search" yaml:"search"`
	// compute block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#compute Dashboard#compute}
	Compute *DashboardWidgetGroupDefinitionWidgetProductAnalyticsFunnelDefinitionRequestQueryCompute `field:"optional" json:"compute" yaml:"compute"`
	// group_by block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#group_by Dashboard#group_by}
	GroupBy interface{} `field:"optional" json:"groupBy" yaml:"groupBy"`
	// Subquery identifier.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#subquery_id Dashboard#subquery_id}
	SubqueryId *string `field:"optional" json:"subqueryId" yaml:"subqueryId"`
}

