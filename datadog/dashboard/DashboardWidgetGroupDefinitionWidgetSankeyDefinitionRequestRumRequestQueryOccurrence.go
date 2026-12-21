// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetGroupDefinitionWidgetSankeyDefinitionRequestRumRequestQueryOccurrence struct {
	// The comparison operator used for the occurrence filter.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#operator Dashboard#operator}
	Operator *string `field:"optional" json:"operator" yaml:"operator"`
	// The threshold value to compare occurrence counts against.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#value Dashboard#value}
	Value *string `field:"optional" json:"value" yaml:"value"`
}

