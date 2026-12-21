// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package rumexclusionfilter

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type RumExclusionFilterConfig struct {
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
	// RUM application ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/rum_exclusion_filter#application_id RumExclusionFilter#application_id}
	ApplicationId *string `field:"required" json:"applicationId" yaml:"applicationId"`
	// The type of RUM events to filter on.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/rum_exclusion_filter#event_type RumExclusionFilter#event_type}
	EventType *string `field:"required" json:"eventType" yaml:"eventType"`
	// The name of the exclusion filter.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/rum_exclusion_filter#name RumExclusionFilter#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Whether the exclusion filter is active. Defaults to `true`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/rum_exclusion_filter#enabled RumExclusionFilter#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// Additional query used to further restrict which RUM events are excluded. Defaults to `""`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/rum_exclusion_filter#query RumExclusionFilter#query}
	Query *string `field:"optional" json:"query" yaml:"query"`
}

