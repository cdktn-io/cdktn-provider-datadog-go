// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetGroupDefinitionWidgetHostmapDefinitionRequestProjectionDimension struct {
	// Source column name from the dataset.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#column Dashboard#column}
	Column *string `field:"required" json:"column" yaml:"column"`
	// Visual dimension driven by the dataset column. Valid values are `node`, `fill`, `size`, `group`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#dimension Dashboard#dimension}
	Dimension *string `field:"required" json:"dimension" yaml:"dimension"`
	// Alias used to label the column instead of its name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#alias Dashboard#alias}
	Alias *string `field:"optional" json:"alias" yaml:"alias"`
	// number_format block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#number_format Dashboard#number_format}
	NumberFormat *DashboardWidgetGroupDefinitionWidgetHostmapDefinitionRequestProjectionDimensionNumberFormat `field:"optional" json:"numberFormat" yaml:"numberFormat"`
}

