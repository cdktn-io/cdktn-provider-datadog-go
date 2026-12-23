// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package oidcprovider

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type OidcProviderConfig struct {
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
	// Expected token audiences.
	//
	// At least one audience is required. When `org_uuid_source` is `aud`, include datadog/{org_uuid} for the organization creating the provider.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/oidc_provider#audiences OidcProvider#audiences}
	Audiences *[]*string `field:"required" json:"audiences" yaml:"audiences"`
	// How the signing keys are discovered. Valid values are `direct_jwks`, `oidc_discovery`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/oidc_provider#discovery_type OidcProvider#discovery_type}
	DiscoveryType *string `field:"required" json:"discoveryType" yaml:"discoveryType"`
	// HTTPS issuer URL that must match the token issuer.
	//
	// For oidc_discovery, signing keys are located through the issuer discovery document.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/oidc_provider#issuer_url OidcProvider#issuer_url}
	IssuerUrl *string `field:"required" json:"issuerUrl" yaml:"issuerUrl"`
	// Name identifying the provider within the organization.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/oidc_provider#provider_name OidcProvider#provider_name}
	ProviderName *string `field:"required" json:"providerName" yaml:"providerName"`
	// Claim used by legacy identity_pattern mappings and in identity logs. Defaults to `"sub"`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/oidc_provider#identity_claim_name OidcProvider#identity_claim_name}
	IdentityClaimName *string `field:"optional" json:"identityClaimName" yaml:"identityClaimName"`
	// HTTPS JSON Web Key Set URL. Required when `discovery_type` is `direct_jwks`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/oidc_provider#jwks_url OidcProvider#jwks_url}
	JwksUrl *string `field:"optional" json:"jwksUrl" yaml:"jwksUrl"`
	// Optional name of the token claim containing the Datadog organization UUID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/oidc_provider#org_uuid_claim_name OidcProvider#org_uuid_claim_name}
	OrgUuidClaimName *string `field:"optional" json:"orgUuidClaimName" yaml:"orgUuidClaimName"`
	// Source of the organization UUID in the signed token.
	//
	// The `aud` source accepts a datadog/{org_uuid} audience. Valid values are `aud`, `dd_org_uuid`. Defaults to `"dd_org_uuid"`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/oidc_provider#org_uuid_source OidcProvider#org_uuid_source}
	OrgUuidSource *string `field:"optional" json:"orgUuidSource" yaml:"orgUuidSource"`
	// Claim matchers required for every token from this provider, in addition to the persona mapping matchers.
	//
	// Shared issuers can require an exact tenant claim.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/oidc_provider#required_claims OidcProvider#required_claims}
	RequiredClaims interface{} `field:"optional" json:"requiredClaims" yaml:"requiredClaims"`
}

