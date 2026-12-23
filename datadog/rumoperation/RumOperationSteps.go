// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package rumoperation


type RumOperationSteps struct {
	// Lifecycle transition triggered by this step. Valid values are `start`, `update`, `stop`, `error`, `abandoned`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/rum_operation#type RumOperation#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// Rule combining several predicates into this step. Exactly one of `nodes` or `composite` must be set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/rum_operation#composite RumOperation#composite}
	Composite *RumOperationStepsComposite `field:"optional" json:"composite" yaml:"composite"`
	// Queries matched by this step. Exactly one of `nodes` or `composite` must be set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/rum_operation#nodes RumOperation#nodes}
	Nodes interface{} `field:"optional" json:"nodes" yaml:"nodes"`
}

