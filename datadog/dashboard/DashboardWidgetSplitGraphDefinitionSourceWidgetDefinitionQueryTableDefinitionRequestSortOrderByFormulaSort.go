// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetSplitGraphDefinitionSourceWidgetDefinitionQueryTableDefinitionRequestSortOrderByFormulaSort struct {
	// The index of the formula to sort by.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#index Dashboard#index}
	Index *float64 `field:"required" json:"index" yaml:"index"`
	// Widget sorting direction. Valid values are `asc`, `desc`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#order Dashboard#order}
	Order *string `field:"required" json:"order" yaml:"order"`
}

