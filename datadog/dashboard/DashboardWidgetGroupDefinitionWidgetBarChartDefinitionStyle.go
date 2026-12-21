// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetGroupDefinitionWidgetBarChartDefinitionStyle struct {
	// display block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#display Dashboard#display}
	Display *DashboardWidgetGroupDefinitionWidgetBarChartDefinitionStyleDisplay `field:"optional" json:"display" yaml:"display"`
	// Color palette for the bar chart.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#palette Dashboard#palette}
	Palette *string `field:"optional" json:"palette" yaml:"palette"`
	// Scaling definition for the bar chart. Valid values are `absolute`, `relative`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#scaling Dashboard#scaling}
	Scaling *string `field:"optional" json:"scaling" yaml:"scaling"`
}

