// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package powerpackv2


type PowerpackV2WidgetGroupDefinitionWidgetHostmapDefinitionRequestChildEnrichmentFormula struct {
	// Visual dimension driven by the formula. Valid values are `node`, `fill`, `size`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/powerpack_v2#dimension PowerpackV2#dimension}
	Dimension *string `field:"required" json:"dimension" yaml:"dimension"`
	// String expression built from queries, formulas, and functions.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/powerpack_v2#formula_expression PowerpackV2#formula_expression}
	FormulaExpression *string `field:"required" json:"formulaExpression" yaml:"formulaExpression"`
	// Expression alias.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/powerpack_v2#alias PowerpackV2#alias}
	Alias *string `field:"optional" json:"alias" yaml:"alias"`
	// number_format block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/powerpack_v2#number_format PowerpackV2#number_format}
	NumberFormat *PowerpackV2WidgetGroupDefinitionWidgetHostmapDefinitionRequestChildEnrichmentFormulaNumberFormat `field:"optional" json:"numberFormat" yaml:"numberFormat"`
}

