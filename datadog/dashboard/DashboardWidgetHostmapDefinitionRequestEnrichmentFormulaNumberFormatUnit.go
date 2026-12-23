// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetHostmapDefinitionRequestEnrichmentFormulaNumberFormatUnit struct {
	// canonical block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#canonical Dashboard#canonical}
	Canonical *DashboardWidgetHostmapDefinitionRequestEnrichmentFormulaNumberFormatUnitCanonical `field:"optional" json:"canonical" yaml:"canonical"`
	// custom block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#custom Dashboard#custom}
	Custom *DashboardWidgetHostmapDefinitionRequestEnrichmentFormulaNumberFormatUnitCustom `field:"optional" json:"custom" yaml:"custom"`
}

