// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetSplitGraphDefinitionSourceWidgetDefinitionScatterplotDefinitionRequestScatterplotTableQueryRetentionQuerySearchCohortCriteriaTimeIntervalValue struct {
	// Type of calendar interval. Valid values are `day`, `week`, `month`, `year`, `quarter`, `minute`, `hour`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#type Dashboard#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// Alignment of the calendar interval.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#alignment Dashboard#alignment}
	Alignment *string `field:"optional" json:"alignment" yaml:"alignment"`
	// Quantity of the calendar interval.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#quantity Dashboard#quantity}
	Quantity *float64 `field:"optional" json:"quantity" yaml:"quantity"`
	// Timezone for the calendar interval.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#timezone Dashboard#timezone}
	Timezone *string `field:"optional" json:"timezone" yaml:"timezone"`
}

