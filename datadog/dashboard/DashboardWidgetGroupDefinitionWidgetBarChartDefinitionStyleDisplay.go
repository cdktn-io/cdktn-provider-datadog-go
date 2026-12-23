// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetGroupDefinitionWidgetBarChartDefinitionStyleDisplay struct {
	// flat block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#flat Dashboard#flat}
	Flat *DashboardWidgetGroupDefinitionWidgetBarChartDefinitionStyleDisplayFlat `field:"optional" json:"flat" yaml:"flat"`
	// stacked block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#stacked Dashboard#stacked}
	Stacked *DashboardWidgetGroupDefinitionWidgetBarChartDefinitionStyleDisplayStacked `field:"optional" json:"stacked" yaml:"stacked"`
}

