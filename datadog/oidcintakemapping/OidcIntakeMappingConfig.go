// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package oidcintakemapping

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type OidcIntakeMappingConfig struct {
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
	// UUID of the registered Custom OIDC provider.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/oidc_intake_mapping#provider_id OidcIntakeMapping#provider_id}
	ProviderId *string `field:"required" json:"providerId" yaml:"providerId"`
	// Workload capabilities enabled on the intake mapping.
	//
	// Supported values are `par_enrollment` (Private Action Runner enrollment; adding or removing it requires the `on_prem_runner_write` permission in addition to the permission to edit the mapping) and `remote_config` (ordinary Agent Remote Configuration, distinct from Remote Configuration Secrets; adding or removing it requires the permission to edit the mapping only). Private Action Runner requires Remote Configuration, so include `remote_config` when enabling `par_enrollment`. Removing a capability stops new workload token issuance for that capability once observed, while already-issued workload tokens for that capability remain valid until expiry (up to 5 minutes). If you omit this field when you create a mapping, no capabilities are enabled. The API rejects unknown and duplicate values.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/oidc_intake_mapping#capabilities OidcIntakeMapping#capabilities}
	Capabilities *[]*string `field:"optional" json:"capabilities" yaml:"capabilities"`
	// Claim conditions that a token must match. A mapping uses either `claim_matchers` or `identity_pattern`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/oidc_intake_mapping#claim_matchers OidcIntakeMapping#claim_matchers}
	ClaimMatchers interface{} `field:"optional" json:"claimMatchers" yaml:"claimMatchers"`
	// Legacy glob pattern matched against the provider identity claim. A mapping uses either `identity_pattern` or `claim_matchers`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/oidc_intake_mapping#identity_pattern OidcIntakeMapping#identity_pattern}
	IdentityPattern *string `field:"optional" json:"identityPattern" yaml:"identityPattern"`
}

