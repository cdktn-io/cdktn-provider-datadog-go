// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetSplitGraphDefinitionSourceWidgetDefinitionScatterplotDefinitionRequestScatterplotTableQueryUserJourneyQuerySearchFiltersAudienceFilters struct {
	// account block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#account Dashboard#account}
	Account interface{} `field:"optional" json:"account" yaml:"account"`
	// An optional filter condition applied to the audience subquery.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#filter_condition Dashboard#filter_condition}
	FilterCondition *string `field:"optional" json:"filterCondition" yaml:"filterCondition"`
	// segment block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#segment Dashboard#segment}
	Segment interface{} `field:"optional" json:"segment" yaml:"segment"`
	// user block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#user Dashboard#user}
	User interface{} `field:"optional" json:"user" yaml:"user"`
}

