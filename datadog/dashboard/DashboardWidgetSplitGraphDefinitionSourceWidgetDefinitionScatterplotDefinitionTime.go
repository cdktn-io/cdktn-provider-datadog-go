// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetSplitGraphDefinitionSourceWidgetDefinitionScatterplotDefinitionTime struct {
	// fixed block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#fixed Dashboard#fixed}
	Fixed *DashboardWidgetSplitGraphDefinitionSourceWidgetDefinitionScatterplotDefinitionTimeFixed `field:"optional" json:"fixed" yaml:"fixed"`
	// live block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#live Dashboard#live}
	Live *DashboardWidgetSplitGraphDefinitionSourceWidgetDefinitionScatterplotDefinitionTimeLive `field:"optional" json:"live" yaml:"live"`
}

