// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetGroupDefinitionWidgetDistributionDefinitionYaxis struct {
	// True includes zero.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#include_zero Dashboard#include_zero}
	IncludeZero interface{} `field:"optional" json:"includeZero" yaml:"includeZero"`
	// The label of the axis to display on the graph.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#label Dashboard#label}
	Label *string `field:"optional" json:"label" yaml:"label"`
	// Specifies the maximum value to show on the y-axis. It takes a number, or auto for default behavior.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#max Dashboard#max}
	Max *string `field:"optional" json:"max" yaml:"max"`
	// Specifies minimum value to show on the y-axis. It takes a number, or auto for default behavior.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#min Dashboard#min}
	Min *string `field:"optional" json:"min" yaml:"min"`
	// Specifies the scale type. Possible values are `linear` or `log`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#scale Dashboard#scale}
	Scale *string `field:"optional" json:"scale" yaml:"scale"`
}

