// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package statuspagedegradationtemplate


type StatusPageDegradationTemplateUpdates struct {
	// The pre-filled degradation status for this update. Valid values are: investigating, identified, monitoring, resolved.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page_degradation_template#status StatusPageDegradationTemplate#status}
	Status *string `field:"required" json:"status" yaml:"status"`
	// The pre-filled message for this update.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page_degradation_template#message StatusPageDegradationTemplate#message}
	Message *string `field:"optional" json:"message" yaml:"message"`
}

