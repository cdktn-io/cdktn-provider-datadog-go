// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitorconfigpolicy


type MonitorConfigPolicyDowntimePolicy struct {
	// The maximum allowed downtime duration, in milliseconds.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor_config_policy#max_duration_ms MonitorConfigPolicy#max_duration_ms}
	MaxDurationMs *float64 `field:"required" json:"maxDurationMs" yaml:"maxDurationMs"`
}

