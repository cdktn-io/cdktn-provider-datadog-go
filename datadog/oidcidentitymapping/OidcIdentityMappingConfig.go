// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package oidcidentitymapping

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type OidcIdentityMappingConfig struct {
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
	// UUID of the Datadog user or service account to authenticate as.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/oidc_identity_mapping#account_uuid OidcIdentityMapping#account_uuid}
	AccountUuid *string `field:"required" json:"accountUuid" yaml:"accountUuid"`
	// UUID of the registered Custom OIDC provider.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/oidc_identity_mapping#provider_id OidcIdentityMapping#provider_id}
	ProviderId *string `field:"required" json:"providerId" yaml:"providerId"`
	// Every claim condition must match. Supply claim_matchers or identity_pattern, but not both.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/oidc_identity_mapping#claim_matchers OidcIdentityMapping#claim_matchers}
	ClaimMatchers interface{} `field:"optional" json:"claimMatchers" yaml:"claimMatchers"`
	// Legacy glob pattern matched against the provider identity claim.
	//
	// Supply this or claim_matchers, but not both. Prefer claim_matchers with exact mode for a single Kubernetes service account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/oidc_identity_mapping#identity_pattern OidcIdentityMapping#identity_pattern}
	IdentityPattern *string `field:"optional" json:"identityPattern" yaml:"identityPattern"`
}

