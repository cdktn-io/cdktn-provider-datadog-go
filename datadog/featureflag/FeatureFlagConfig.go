// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package featureflag

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type FeatureFlagConfig struct {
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
	// Stable flag key used by applications.
	//
	// Cannot be changed after creation. Declare a separate resource to create a new flag while keeping this flag. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/feature_flag#key FeatureFlag#key}
	Key *string `field:"required" json:"key" yaml:"key"`
	// Display name of the flag. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/feature_flag#name FeatureFlag#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Variant value type.
	//
	// Cannot be changed after creation. Declare a separate resource to create a new flag while keeping this flag. Valid values are `BOOLEAN`, `INTEGER`, `NUMERIC`, `STRING`, `JSON`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/feature_flag#value_type FeatureFlag#value_type}
	ValueType *string `field:"required" json:"valueType" yaml:"valueType"`
	// Complete set of variants keyed by stable variant key (1–200 UTF-8 bytes).
	//
	// Boolean flags require one true and one false variant. Use the optional default_variant_key to choose the initial default variant of the environments that exist at creation. A name cannot move from one existing variant to another in the same apply (for example, swapping two names); rename through an unused name in separate applies.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/feature_flag#variants FeatureFlag#variants}
	Variants interface{} `field:"required" json:"variants" yaml:"variants"`
	// Key of the initial default variant for every Datadog environment that exists when Terraform creates the flag.
	//
	// Must match a key in variants. When omitted, creation uses the API's implicit default: the true variant for BOOLEAN flags (the Datadog UI instead starts new BOOLEAN flags on false), otherwise the alphabetically first variant key. Applies only at creation: environments created later don't use it, and each environment's default is then managed in Datadog. Changing it, or adding it to a flag that already exists, fails at plan time; the flag is never replaced. Removing it from the configuration changes nothing; state keeps the value used at creation. It is not returned by Datadog, so import leaves it unset.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/feature_flag#default_variant_key FeatureFlag#default_variant_key}
	DefaultVariantKey *string `field:"optional" json:"defaultVariantKey" yaml:"defaultVariantKey"`
	// Description of the flag. Removing this attribute clears it. Defaults to `""`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/feature_flag#description FeatureFlag#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// SDK availability.
	//
	// When omitted, creation uses the server default and updates preserve the current availability. Valid values are `ALL`, `CLIENT`, `SERVER`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/feature_flag#distribution_channel FeatureFlag#distribution_channel}
	DistributionChannel *string `field:"optional" json:"distributionChannel" yaml:"distributionChannel"`
	// JSON schema for JSON-type variant values. Removing this attribute clears the schema.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/feature_flag#json_schema FeatureFlag#json_schema}
	JsonSchema *string `field:"optional" json:"jsonSchema" yaml:"jsonSchema"`
	// Whether UI changes to this flag require approval.
	//
	// When omitted, creation uses the server default and updates preserve the current setting. Terraform applies synchronously using the caller's approval override permission, even when this setting is true. Disabling approval requires approval override permission.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/feature_flag#require_approval FeatureFlag#require_approval}
	RequireApproval interface{} `field:"optional" json:"requireApproval" yaml:"requireApproval"`
	// Complete set of tags, including any `team:<team-handle>` tag that sets the owning team.
	//
	// Removing this attribute clears all tags, including the owning team.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/feature_flag#tags FeatureFlag#tags}
	Tags *[]*string `field:"optional" json:"tags" yaml:"tags"`
}

