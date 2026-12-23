// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetSplitGraphDefinitionSourceWidgetDefinitionQueryTableDefinitionRequestSort struct {
	// The number of items to limit the widget to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#count Dashboard#count}
	Count *float64 `field:"optional" json:"count" yaml:"count"`
	// order_by block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#order_by Dashboard#order_by}
	OrderBy interface{} `field:"optional" json:"orderBy" yaml:"orderBy"`
}

