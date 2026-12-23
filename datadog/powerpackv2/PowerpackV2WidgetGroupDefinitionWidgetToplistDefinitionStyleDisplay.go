// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package powerpackv2


type PowerpackV2WidgetGroupDefinitionWidgetToplistDefinitionStyleDisplay struct {
	// flat block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/powerpack_v2#flat PowerpackV2#flat}
	Flat *PowerpackV2WidgetGroupDefinitionWidgetToplistDefinitionStyleDisplayFlat `field:"optional" json:"flat" yaml:"flat"`
	// stacked block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/powerpack_v2#stacked PowerpackV2#stacked}
	Stacked *PowerpackV2WidgetGroupDefinitionWidgetToplistDefinitionStyleDisplayStacked `field:"optional" json:"stacked" yaml:"stacked"`
	// Legacy display type for the widget. Valid values are `stacked`, `flat`. **Deprecated.** Use the `stacked` or `flat` block instead.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/powerpack_v2#type PowerpackV2#type}
	Type *string `field:"optional" json:"type" yaml:"type"`
}

