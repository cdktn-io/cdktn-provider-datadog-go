// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package statuspagecomponent


type StatusPageComponentComponents struct {
	// The name of the sub-component.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page_component#name StatusPageComponent#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The type of the sub-component. Valid value is: component.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page_component#type StatusPageComponent#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The position of the sub-component within the group.
	//
	// Either every sub-component in the group must set this, or none of them should - if all are omitted, position is inferred from declaration order for a new group, or defaults to `0` (i.e. the front of the group, shifting existing siblings back) when adding a single new child to an existing group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page_component#position StatusPageComponent#position}
	Position *float64 `field:"optional" json:"position" yaml:"position"`
}

