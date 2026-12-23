// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package telemetryquota

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type TelemetryQuotaConfig struct {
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
	// The length of the quota window. Changing this value replaces the quota. Valid values are `daily`, `monthly`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/telemetry_quota#granularity TelemetryQuota#granularity}
	Granularity *string `field:"required" json:"granularity" yaml:"granularity"`
	// The maximum number of events allowed in each quota window. Value must be between 1 and 1000000000000.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/telemetry_quota#limit TelemetryQuota#limit}
	Limit *float64 `field:"required" json:"limit" yaml:"limit"`
	// The name of the quota. At most 200 characters.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/telemetry_quota#name TelemetryQuota#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The telemetry source the quota applies to. Changing this value replaces the quota. Valid values are `logs`, `spans`, `metrics`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/telemetry_quota#origin TelemetryQuota#origin}
	Origin *string `field:"required" json:"origin" yaml:"origin"`
	// The percentage of the limit above which all events are dropped.
	//
	// Must be greater than `sampling_threshold` when both are set. Removing it turns dropping off. Value must be between 1 and 150.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/telemetry_quota#dropping_threshold TelemetryQuota#dropping_threshold}
	DroppingThreshold *float64 `field:"optional" json:"droppingThreshold" yaml:"droppingThreshold"`
	// Whether the quota is enforced. Defaults to `true`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/telemetry_quota#enabled TelemetryQuota#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// The usage percentages at which notifications are sent, and the targets that receive them.
	//
	// Updating this list replaces all of the quota's notification thresholds. At most 10 thresholds, each unique.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/telemetry_quota#notification_thresholds TelemetryQuota#notification_thresholds}
	NotificationThresholds interface{} `field:"optional" json:"notificationThresholds" yaml:"notificationThresholds"`
	// The percentage of events to keep while the quota is sampling.
	//
	// Must be set together with `sampling_threshold`. Not supported when `origin` is `metrics`. Removing it turns sampling off. Value must be between 1 and 99.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/telemetry_quota#sampling_rate TelemetryQuota#sampling_rate}
	SamplingRate *float64 `field:"optional" json:"samplingRate" yaml:"samplingRate"`
	// The percentage of the limit above which events are sampled.
	//
	// Must be set together with `sampling_rate`. Not supported when `origin` is `metrics`. Removing it turns sampling off. Value must be between 1 and 149.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/telemetry_quota#sampling_threshold TelemetryQuota#sampling_threshold}
	SamplingThreshold *float64 `field:"optional" json:"samplingThreshold" yaml:"samplingThreshold"`
}

