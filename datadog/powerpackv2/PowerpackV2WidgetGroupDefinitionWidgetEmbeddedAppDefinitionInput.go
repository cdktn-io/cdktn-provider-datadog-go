// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package powerpackv2


type PowerpackV2WidgetGroupDefinitionWidgetEmbeddedAppDefinitionInput struct {
	// Name of the app input.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/powerpack_v2#name PowerpackV2#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// JSON-encoded value of the app input. Use `jsonencode()` for strings, numbers, booleans, objects, and arrays.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/powerpack_v2#value PowerpackV2#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

