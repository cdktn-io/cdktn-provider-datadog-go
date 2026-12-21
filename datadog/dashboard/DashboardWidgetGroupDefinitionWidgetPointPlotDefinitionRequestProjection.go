// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetGroupDefinitionWidgetPointPlotDefinitionRequestProjection struct {
	// dimension block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#dimension Dashboard#dimension}
	Dimension interface{} `field:"required" json:"dimension" yaml:"dimension"`
	// Type of the projection. Must be `point_plot`. Valid values are `point_plot`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#type Dashboard#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// Additional columns to include in the projection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#extra_columns Dashboard#extra_columns}
	ExtraColumns *[]*string `field:"optional" json:"extraColumns" yaml:"extraColumns"`
}

