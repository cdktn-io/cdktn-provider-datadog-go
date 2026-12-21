// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetGroupDefinitionWidgetProductAnalyticsFunnelDefinitionRequest struct {
	// query block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#query Dashboard#query}
	Query *DashboardWidgetGroupDefinitionWidgetProductAnalyticsFunnelDefinitionRequestQuery `field:"required" json:"query" yaml:"query"`
	// Request type for the Product Analytics funnel. Valid values are `user_journey_funnel`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#request_type Dashboard#request_type}
	RequestType *string `field:"required" json:"requestType" yaml:"requestType"`
	// Segments to compare in the funnel.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#comparison_segments Dashboard#comparison_segments}
	ComparisonSegments *[]*string `field:"optional" json:"comparisonSegments" yaml:"comparisonSegments"`
	// comparison_time block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#comparison_time Dashboard#comparison_time}
	ComparisonTime *DashboardWidgetGroupDefinitionWidgetProductAnalyticsFunnelDefinitionRequestComparisonTime `field:"optional" json:"comparisonTime" yaml:"comparisonTime"`
}

