// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package powerpackv2


type PowerpackV2WidgetGroupDefinitionWidgetHostmapDefinitionRequestProjectionDimension struct {
	// Source column name from the dataset.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/powerpack_v2#column PowerpackV2#column}
	Column *string `field:"required" json:"column" yaml:"column"`
	// Visual dimension driven by the dataset column. Valid values are `node`, `fill`, `size`, `group`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/powerpack_v2#dimension PowerpackV2#dimension}
	Dimension *string `field:"required" json:"dimension" yaml:"dimension"`
	// Alias used to label the column instead of its name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/powerpack_v2#alias PowerpackV2#alias}
	Alias *string `field:"optional" json:"alias" yaml:"alias"`
	// number_format block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/powerpack_v2#number_format PowerpackV2#number_format}
	NumberFormat *PowerpackV2WidgetGroupDefinitionWidgetHostmapDefinitionRequestProjectionDimensionNumberFormat `field:"optional" json:"numberFormat" yaml:"numberFormat"`
}

