// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetGroupDefinitionWidgetWildcardDefinitionSpecification struct {
	// The Vega or Vega-Lite specification as a JSON string. Use `jsonencode()` to encode the specification.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#contents Dashboard#contents}
	Contents *string `field:"required" json:"contents" yaml:"contents"`
	// The type of specification (Vega or Vega-Lite). Valid values are `vega`, `vega-lite`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#type Dashboard#type}
	Type *string `field:"required" json:"type" yaml:"type"`
}

