// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor


type MonitorVariablesDataQualityQueryMonitorOptionsModelConfiguration struct {
	// Number of days after which an open alert is automatically resolved.
	//
	// When unset, alerts stay open until the measure returns within bounds.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#auto_resolve_days Monitor#auto_resolve_days}
	AutoResolveDays *float64 `field:"optional" json:"autoResolveDays" yaml:"autoResolveDays"`
	// Whether to alert when the measure stops changing entirely. Defaults to `true`. Defaults to `true`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#enable_flatline_detection Monitor#enable_flatline_detection}
	EnableFlatlineDetection interface{} `field:"optional" json:"enableFlatlineDetection" yaml:"enableFlatlineDetection"`
	// Function applied to the measure before it is compared against the predicted bounds. Valid values are `DIFF`, `DIFF_PERCENT`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#function Monitor#function}
	Function *string `field:"optional" json:"function" yaml:"function"`
	// Minimum distance between the predicted value and the lower bound.
	//
	// Widening the lower bound to at least this size suppresses alerts on small downward deviations. When unset, no minimum is enforced.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#min_lower_bound_size Monitor#min_lower_bound_size}
	MinLowerBoundSize *float64 `field:"optional" json:"minLowerBoundSize" yaml:"minLowerBoundSize"`
	// Minimum distance between the predicted value and the upper bound.
	//
	// Widening the upper bound to at least this size suppresses alerts on small upward deviations. When unset, no minimum is enforced.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#min_upper_bound_size Monitor#min_upper_bound_size}
	MinUpperBoundSize *float64 `field:"optional" json:"minUpperBoundSize" yaml:"minUpperBoundSize"`
	// Restricts which predicted bound the monitor alerts on.
	//
	// When unset, the monitor alerts on both. Valid values are `UPPER_ONLY`, `LOWER_ONLY`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#model_bounds_override Monitor#model_bounds_override}
	ModelBoundsOverride *string `field:"optional" json:"modelBoundsOverride" yaml:"modelBoundsOverride"`
}

