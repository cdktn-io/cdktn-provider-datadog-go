// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetGroupDefinitionWidgetPointPlotDefinitionRequestProjectionDimension struct {
	// Source column name from the dataset.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#column Dashboard#column}
	Column *string `field:"required" json:"column" yaml:"column"`
	// Dimension of the point plot. Valid values are `group`, `time`, `y`, `radius`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#dimension Dashboard#dimension}
	Dimension *string `field:"required" json:"dimension" yaml:"dimension"`
	// Alias for the column.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#alias Dashboard#alias}
	Alias *string `field:"optional" json:"alias" yaml:"alias"`
}

