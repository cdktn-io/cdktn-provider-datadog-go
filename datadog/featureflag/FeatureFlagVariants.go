// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package featureflag


type FeatureFlagVariants struct {
	// Unique, nonempty display name within the flag, at most 200 UTF-8 bytes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/feature_flag#name FeatureFlag#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// JSON-encoded variant value, typically jsonencode(...). JSON flags require an object. STRING values may be empty. Boolean values cannot change in place.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/feature_flag#value FeatureFlag#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

