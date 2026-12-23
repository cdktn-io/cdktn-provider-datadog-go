// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package workflowautomation

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type WorkflowAutomationConfig struct {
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
	// Description of the workflow.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/workflow_automation#description WorkflowAutomation#description}
	Description *string `field:"required" json:"description" yaml:"description"`
	// Name of the workflow. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/workflow_automation#name WorkflowAutomation#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Set the workflow to published or unpublished.
	//
	// Workflows in an unpublished state are only executable through manual runs. Automatic triggers such as Schedule do not execute the workflow until it is published.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/workflow_automation#published WorkflowAutomation#published}
	Published interface{} `field:"required" json:"published" yaml:"published"`
	// The spec defines what the workflow does.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/workflow_automation#spec_json WorkflowAutomation#spec_json}
	SpecJson *string `field:"required" json:"specJson" yaml:"specJson"`
	// Tags of the workflow.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/workflow_automation#tags WorkflowAutomation#tags}
	Tags *[]*string `field:"required" json:"tags" yaml:"tags"`
	// Identity used to run the workflow. When omitted, the server-managed value is preserved.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/workflow_automation#run_as WorkflowAutomation#run_as}
	RunAs *WorkflowAutomationRunAs `field:"optional" json:"runAs" yaml:"runAs"`
	// Whether the workflow requires sensitive privileges to run.
	//
	// When omitted, the server-managed value is preserved. Only the workflow owner can update this field. This allows it to run actions that use [Execution Policies](https://docs.datadoghq.com/actions/private_actions/execution_policies/).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/workflow_automation#sensitive_privileges WorkflowAutomation#sensitive_privileges}
	SensitivePrivileges interface{} `field:"optional" json:"sensitivePrivileges" yaml:"sensitivePrivileges"`
	// If a webhook trigger is defined on this workflow, a webhookSecret is required and should be provided here.
	//
	// String length must be at least 16.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/workflow_automation#webhook_secret WorkflowAutomation#webhook_secret}
	WebhookSecret *string `field:"optional" json:"webhookSecret" yaml:"webhookSecret"`
}

