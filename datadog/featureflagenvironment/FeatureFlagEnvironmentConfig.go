// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package featureflagenvironment

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type FeatureFlagEnvironmentConfig struct {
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
	// The name of the environment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/feature_flag_environment#name FeatureFlagEnvironment#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// List of queries to define the environment scope.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/feature_flag_environment#queries FeatureFlagEnvironment#queries}
	Queries *[]*string `field:"required" json:"queries" yaml:"queries"`
	// Indicates whether this is a production environment. Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/feature_flag_environment#is_production FeatureFlagEnvironment#is_production}
	IsProduction interface{} `field:"optional" json:"isProduction" yaml:"isProduction"`
	// Indicates whether feature flag evaluation events include original targeting identifiers and full evaluation context.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/feature_flag_environment#observe_full_evaluation_data FeatureFlagEnvironment#observe_full_evaluation_data}
	ObserveFullEvaluationData interface{} `field:"optional" json:"observeFullEvaluationData" yaml:"observeFullEvaluationData"`
	// Indicates whether feature flag changes require approval in this environment. Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/feature_flag_environment#require_feature_flag_approval FeatureFlagEnvironment#require_feature_flag_approval}
	RequireFeatureFlagApproval interface{} `field:"optional" json:"requireFeatureFlagApproval" yaml:"requireFeatureFlagApproval"`
	// The associated Custom OIDC provider ID, or `null` when no provider is associated.
	//
	// Disabled environments may retain a provider association.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/feature_flag_environment#subject_authorization_oidc_provider_id FeatureFlagEnvironment#subject_authorization_oidc_provider_id}
	SubjectAuthorizationOidcProviderId *string `field:"optional" json:"subjectAuthorizationOidcProviderId" yaml:"subjectAuthorizationOidcProviderId"`
	// Whether assignment requests for this environment require subject authorization.
	//
	// Allowed values are `disabled` and `enabled`. Enabling requires a provider ID formatted as a nonzero UUID. If omitted on create, defaults to `disabled`. If omitted on update, the stored state is preserved. `null` is not accepted. This setting applies only to the current Datadog site and is not copied to other sites. Before you enable it, configure an eligible Custom OIDC provider in the same organization and site, and verify that the provider's keys are published. Assignment requests fail when the required verification configuration is unavailable. Valid values are `disabled`, `enabled`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/feature_flag_environment#subject_authorization_state FeatureFlagEnvironment#subject_authorization_state}
	SubjectAuthorizationState *string `field:"optional" json:"subjectAuthorizationState" yaml:"subjectAuthorizationState"`
}

