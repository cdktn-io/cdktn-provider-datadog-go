// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package eventpipeline

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type EventPipelineConfig struct {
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
	// The name of the event pipeline.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#name EventPipeline#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// A description of the event pipeline. Omit it for no description; an empty string isn't accepted.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#description EventPipeline#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The filter that selects which events the pipeline processes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#filter EventPipeline#filter}
	Filter *EventPipelineFilter `field:"optional" json:"filter" yaml:"filter"`
	// Whether the event pipeline is enabled. Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#is_enabled EventPipeline#is_enabled}
	IsEnabled interface{} `field:"optional" json:"isEnabled" yaml:"isEnabled"`
	// The ordered list of processors applied to events that match the pipeline filter.
	//
	// Each entry must set exactly one processor type. Omit it for a pipeline without processors; an empty list isn't accepted.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#processors EventPipeline#processors}
	Processors interface{} `field:"optional" json:"processors" yaml:"processors"`
	// A list of tags associated with the event pipeline. Omit it for no tags; an empty list isn't accepted.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#tags EventPipeline#tags}
	Tags *[]*string `field:"optional" json:"tags" yaml:"tags"`
}

