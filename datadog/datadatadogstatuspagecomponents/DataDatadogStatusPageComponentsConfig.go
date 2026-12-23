// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatadogstatuspagecomponents

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DataDatadogStatusPageComponentsConfig struct {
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
	// The ID of the status page whose components to list.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/data-sources/status_page_components#page_id DataDatadogStatusPageComponents#page_id}
	PageId *string `field:"required" json:"pageId" yaml:"pageId"`
	// Filter the results to components with this exact name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/data-sources/status_page_components#name DataDatadogStatusPageComponents#name}
	Name *string `field:"optional" json:"name" yaml:"name"`
	// Filter the results by type (`component` or `group`).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/data-sources/status_page_components#type DataDatadogStatusPageComponents#type}
	Type *string `field:"optional" json:"type" yaml:"type"`
}

