// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor


type MonitorVariablesDataJobsQueryMonitorOptions struct {
	// Deprecated compatibility option retained for existing configurations.
	//
	// Has no effect without organization-level enablement; contact Datadog Support before new use. Preserve existing values until a coordinated migration is available. Alert separately for each failed run instead of on the count of trailing failures. Only supported for `failed_runs` monitors with the `aastra` query dialect, a `> 0` threshold with no warning threshold, an evaluation window of at most two days, and renotification disabled. **Deprecated.** Retained for compatibility. Contact Datadog Support before new use; organization-level enablement is required. Preserve existing values until a coordinated migration is available.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/monitor#alert_on_every_failure Monitor#alert_on_every_failure}
	AlertOnEveryFailure interface{} `field:"optional" json:"alertOnEveryFailure" yaml:"alertOnEveryFailure"`
}

