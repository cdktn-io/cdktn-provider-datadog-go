// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package statuspageemailaccesspolicy

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type StatusPageEmailAccessPolicyConfig struct {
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
	// The effect applied when an email address matches the policy.
	//
	// Deny policies take precedence over allow policies. Valid values are `allow`, `deny`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page_email_access_policy#effect StatusPageEmailAccessPolicy#effect}
	Effect *string `field:"required" json:"effect" yaml:"effect"`
	// The ID of the private status page this email access policy belongs to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page_email_access_policy#page_id StatusPageEmailAccessPolicy#page_id}
	PageId *string `field:"required" json:"pageId" yaml:"pageId"`
	// The email address pattern matched by the policy.
	//
	// Supports an exact address (`user@example.com`), all addresses in a domain (`@example.com`), or all addresses in subdomains (`@*.example.com`).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page_email_access_policy#pattern StatusPageEmailAccessPolicy#pattern}
	Pattern *string `field:"required" json:"pattern" yaml:"pattern"`
}

