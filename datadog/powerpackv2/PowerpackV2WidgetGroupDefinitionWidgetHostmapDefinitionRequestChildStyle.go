// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package powerpackv2


type PowerpackV2WidgetGroupDefinitionWidgetHostmapDefinitionRequestChildStyle struct {
	// Maximum value for the fill color scale. Omit to use automatic scaling.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/powerpack_v2#fill_max PowerpackV2#fill_max}
	FillMax *float64 `field:"optional" json:"fillMax" yaml:"fillMax"`
	// Minimum value for the fill color scale. Omit to use automatic scaling.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/powerpack_v2#fill_min PowerpackV2#fill_min}
	FillMin *float64 `field:"optional" json:"fillMin" yaml:"fillMin"`
	// Color palette name or alias.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/powerpack_v2#palette PowerpackV2#palette}
	Palette *string `field:"optional" json:"palette" yaml:"palette"`
	// Whether to invert the color palette.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/powerpack_v2#palette_flip PowerpackV2#palette_flip}
	PaletteFlip interface{} `field:"optional" json:"paletteFlip" yaml:"paletteFlip"`
}

