// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package rumoperation


type RumOperationStepsComposite struct {
	// How the predicates combine. Valid values are `all_of`, `in_order`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/rum_operation#kind RumOperation#kind}
	Kind *string `field:"required" json:"kind" yaml:"kind"`
	// Predicates combined by the rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/rum_operation#predicates RumOperation#predicates}
	Predicates interface{} `field:"required" json:"predicates" yaml:"predicates"`
	// Maximum time window, in milliseconds, in which all predicates must match. Value must be between 0 and 1800000.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/rum_operation#max_window_ms RumOperation#max_window_ms}
	MaxWindowMs *float64 `field:"optional" json:"maxWindowMs" yaml:"maxWindowMs"`
}

