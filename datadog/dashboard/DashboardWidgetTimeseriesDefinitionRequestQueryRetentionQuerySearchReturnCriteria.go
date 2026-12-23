// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetTimeseriesDefinitionRequestQueryRetentionQuerySearchReturnCriteria struct {
	// base_query block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#base_query Dashboard#base_query}
	BaseQuery *DashboardWidgetTimeseriesDefinitionRequestQueryRetentionQuerySearchReturnCriteriaBaseQuery `field:"required" json:"baseQuery" yaml:"baseQuery"`
	// time_interval block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#time_interval Dashboard#time_interval}
	TimeInterval *DashboardWidgetTimeseriesDefinitionRequestQueryRetentionQuerySearchReturnCriteriaTimeInterval `field:"optional" json:"timeInterval" yaml:"timeInterval"`
}

