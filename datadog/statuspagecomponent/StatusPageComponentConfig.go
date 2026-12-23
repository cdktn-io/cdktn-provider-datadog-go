// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package statuspagecomponent

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type StatusPageComponentConfig struct {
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
	// The name of the component.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page_component#name StatusPageComponent#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The ID of the status page this component belongs to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page_component#page_id StatusPageComponent#page_id}
	PageId *string `field:"required" json:"pageId" yaml:"pageId"`
	// The position of the component on the status page.
	//
	// Must be between `0` and the current number of existing components on the page, inclusive (that is, it can append one past the current highest position, but cannot skip ahead further or be negative). A `position` value that depends on a sibling component being created first requires an explicit `depends_on` on that sibling to guarantee creation order.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page_component#position StatusPageComponent#position}
	Position *float64 `field:"required" json:"position" yaml:"position"`
	// The type of the component. Valid values are: component, group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page_component#type StatusPageComponent#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The sub-components of a component of type `group`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page_component#components StatusPageComponent#components}
	Components interface{} `field:"optional" json:"components" yaml:"components"`
}

