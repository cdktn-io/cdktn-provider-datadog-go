// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package rumoperation

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type RumOperationConfig struct {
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
	// ID of the RUM application the operation belongs to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/rum_operation#application_id RumOperation#application_id}
	ApplicationId *string `field:"required" json:"applicationId" yaml:"applicationId"`
	// Unique name of the operation within the organization. Must not contain spaces. Changing it recreates the operation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/rum_operation#name RumOperation#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Ordered steps defining how RUM events drive the operation lifecycle.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/rum_operation#steps RumOperation#steps}
	Steps interface{} `field:"required" json:"steps" yaml:"steps"`
	// Category of the operation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/rum_operation#category RumOperation#category}
	Category *string `field:"optional" json:"category" yaml:"category"`
	// Description of the operation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/rum_operation#description RumOperation#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Human readable name of the operation. Defaults to `name`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/rum_operation#display_name RumOperation#display_name}
	DisplayName *string `field:"optional" json:"displayName" yaml:"displayName"`
	// Tags attached to the operation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/rum_operation#tags RumOperation#tags}
	Tags *[]*string `field:"optional" json:"tags" yaml:"tags"`
}

