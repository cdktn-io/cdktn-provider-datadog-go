// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetSankeyDefinitionRequestRumRequest struct {
	// query block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#query Dashboard#query}
	Query *DashboardWidgetSankeyDefinitionRequestRumRequestQuery `field:"required" json:"query" yaml:"query"`
}

