// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package powerpackv2


type PowerpackV2WidgetGroupDefinitionWidgetHostmapDefinitionRequestChildGroupBy struct {
	// Column name from the entity table, such as `cloud_provider`, `tags`, or `labels`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/powerpack_v2#column PowerpackV2#column}
	Column *string `field:"required" json:"column" yaml:"column"`
	// Key within the column for nested attribute types, such as `service` within `tags`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/powerpack_v2#key PowerpackV2#key}
	Key *string `field:"optional" json:"key" yaml:"key"`
}

