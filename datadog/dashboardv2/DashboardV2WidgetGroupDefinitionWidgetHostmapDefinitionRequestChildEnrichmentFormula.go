// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboardv2


type DashboardV2WidgetGroupDefinitionWidgetHostmapDefinitionRequestChildEnrichmentFormula struct {
	// Visual dimension driven by the formula. Valid values are `node`, `fill`, `size`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#dimension DashboardV2#dimension}
	Dimension *string `field:"required" json:"dimension" yaml:"dimension"`
	// String expression built from queries, formulas, and functions.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#formula_expression DashboardV2#formula_expression}
	FormulaExpression *string `field:"required" json:"formulaExpression" yaml:"formulaExpression"`
	// Expression alias.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#alias DashboardV2#alias}
	Alias *string `field:"optional" json:"alias" yaml:"alias"`
	// number_format block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#number_format DashboardV2#number_format}
	NumberFormat *DashboardV2WidgetGroupDefinitionWidgetHostmapDefinitionRequestChildEnrichmentFormulaNumberFormat `field:"optional" json:"numberFormat" yaml:"numberFormat"`
}

