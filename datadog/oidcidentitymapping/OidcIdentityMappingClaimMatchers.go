// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package oidcidentitymapping


type OidcIdentityMappingClaimMatchers struct {
	// Name of the token claim.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/oidc_identity_mapping#claim OidcIdentityMapping#claim}
	Claim *string `field:"required" json:"claim" yaml:"claim"`
	// Accepted values for this claim.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/oidc_identity_mapping#values OidcIdentityMapping#values}
	Values *[]*string `field:"required" json:"values" yaml:"values"`
	// Case-sensitive matching mode.
	//
	// Exact compares strings. Glob matches the entire value: * matches any number of characters, including /, and ? matches one character. Other characters are literal; escaping is not supported. Valid values are `exact`, `glob`. Defaults to `"exact"`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/oidc_identity_mapping#mode OidcIdentityMapping#mode}
	Mode *string `field:"optional" json:"mode" yaml:"mode"`
}

