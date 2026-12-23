// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package hcpterraformidentitymapping

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type HcpTerraformIdentityMappingConfig struct {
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
	// The email or handle of the Datadog user or service account that the HCP Terraform workload authenticates as.
	//
	// For a Terraform-managed service account, prefer the stable UUID exported by `datadog_service_account.id`; Datadog accepts it as the service account identifier. Datadog normalizes an email to the account's handle, so the handle form is the only value that survives `terraform import` unchanged — importing a mapping configured by email produces a diff on this attribute, which forces replacement. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/hcp_terraform_identity_mapping#account_identifier HcpTerraformIdentityMapping#account_identifier}
	AccountIdentifier *string `field:"required" json:"accountIdentifier" yaml:"accountIdentifier"`
	// The HCP Terraform workload identity token issuer URL.
	//
	// Must be `https://app.terraform.io` for HCP Terraform US or `https://app.eu.terraform.io` for HCP Terraform EU. Valid values are `https://app.terraform.io`, `https://app.eu.terraform.io`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/hcp_terraform_identity_mapping#issuer_url HcpTerraformIdentityMapping#issuer_url}
	IssuerUrl *string `field:"required" json:"issuerUrl" yaml:"issuerUrl"`
	// The pattern matched against the `sub` claim of HCP Terraform workload identity tokens.
	//
	// Use `organization:<org>:project:<project>:workspace:<workspace>:run_phase:<plan|apply>` for workspace runs, or `organization:<org>:module:<module>:operation:test_run` for module test runs. Segments are HCP Terraform names, not IDs; any segment except the organization may be `*`. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/hcp_terraform_identity_mapping#sub_pattern HcpTerraformIdentityMapping#sub_pattern}
	SubPattern *string `field:"required" json:"subPattern" yaml:"subPattern"`
}

