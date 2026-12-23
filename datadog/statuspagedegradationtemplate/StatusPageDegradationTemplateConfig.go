// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package statuspagedegradationtemplate

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type StatusPageDegradationTemplateConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// The name of the degradation template.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page_degradation_template#name StatusPageDegradationTemplate#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The ID of the status page this degradation template belongs to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page_degradation_template#page_id StatusPageDegradationTemplate#page_id}
	PageId *string `field:"required" json:"pageId" yaml:"pageId"`
	// The components affected by a degradation created from this template.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page_degradation_template#components_affected StatusPageDegradationTemplate#components_affected}
	ComponentsAffected interface{} `field:"optional" json:"componentsAffected" yaml:"componentsAffected"`
	// The title used for a degradation created from this template.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page_degradation_template#degradation_title StatusPageDegradationTemplate#degradation_title}
	DegradationTitle *string `field:"optional" json:"degradationTitle" yaml:"degradationTitle"`
	// The pre-filled updates for a degradation created from this template.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page_degradation_template#updates StatusPageDegradationTemplate#updates}
	Updates interface{} `field:"optional" json:"updates" yaml:"updates"`
}

