// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetSplitGraphDefinitionSourceWidgetDefinitionQueryValueDefinitionRequestComparisonDurationCustomTimeframe struct {
	// Start time in milliseconds since epoch.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#from Dashboard#from}
	From *float64 `field:"required" json:"from" yaml:"from"`
	// End time in milliseconds since epoch.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#to Dashboard#to}
	To *float64 `field:"required" json:"to" yaml:"to"`
}

