// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetSplitGraphDefinitionSourceWidgetDefinitionScatterplotDefinitionRequestScatterplotTableQueryUserJourneyQuerySearchJoinKeys struct {
	// Primary join key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#primary Dashboard#primary}
	Primary *string `field:"required" json:"primary" yaml:"primary"`
	// Secondary join keys.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#secondary Dashboard#secondary}
	Secondary *[]*string `field:"optional" json:"secondary" yaml:"secondary"`
}

