// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboardv2


type DashboardV2WidgetGroupDefinitionWidgetHostmapDefinitionRequestProjectionDimension struct {
	// Source column name from the dataset.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#column DashboardV2#column}
	Column *string `field:"required" json:"column" yaml:"column"`
	// Visual dimension driven by the dataset column. Valid values are `node`, `fill`, `size`, `group`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#dimension DashboardV2#dimension}
	Dimension *string `field:"required" json:"dimension" yaml:"dimension"`
	// Alias used to label the column instead of its name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#alias DashboardV2#alias}
	Alias *string `field:"optional" json:"alias" yaml:"alias"`
	// number_format block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#number_format DashboardV2#number_format}
	NumberFormat *DashboardV2WidgetGroupDefinitionWidgetHostmapDefinitionRequestProjectionDimensionNumberFormat `field:"optional" json:"numberFormat" yaml:"numberFormat"`
}

