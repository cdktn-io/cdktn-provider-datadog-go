// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package statuspagedegradationtemplate


type StatusPageDegradationTemplateComponentsAffected struct {
	// The ID of the affected component.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page_degradation_template#id StatusPageDegradationTemplate#id}
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"required" json:"id" yaml:"id"`
	// The pre-filled status for this component. Valid values are: operational, degraded, partial_outage, major_outage.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page_degradation_template#status StatusPageDegradationTemplate#status}
	Status *string `field:"required" json:"status" yaml:"status"`
	// The name of the affected component.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page_degradation_template#name StatusPageDegradationTemplate#name}
	Name *string `field:"optional" json:"name" yaml:"name"`
}

