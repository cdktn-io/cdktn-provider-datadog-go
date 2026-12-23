// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationcoreweavecloudaccount


type IntegrationCoreweaveCloudAccountAuthenticationCoreWeaveCloudIntegrationAccountApiTokenAuth struct {
	// Secret CoreWeave API access token used to authenticate with CoreWeave.
	//
	// Values that do not start with `CW-SECRET-` are rejected with a `422` response. Exactly one of `api_token` or `api_token_wo` must be set. Prefer `api_token_wo`, which Terraform 1.11+ keeps out of state; this attribute is stored in Terraform state.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_coreweave_cloud_account#api_token IntegrationCoreweaveCloudAccount#api_token}
	ApiToken *string `field:"optional" json:"apiToken" yaml:"apiToken"`
	// Secret CoreWeave API access token used to authenticate with CoreWeave.
	//
	// Values that do not start with `CW-SECRET-` are rejected with a `422` response. This write-only value is not stored in Terraform state. Requires Terraform 1.11+.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_coreweave_cloud_account#api_token_wo IntegrationCoreweaveCloudAccount#api_token_wo}
	ApiTokenWo *string `field:"optional" json:"apiTokenWo" yaml:"apiTokenWo"`
	// Version trigger for api_token_wo rotation. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_coreweave_cloud_account#api_token_wo_version IntegrationCoreweaveCloudAccount#api_token_wo_version}
	ApiTokenWoVersion *string `field:"optional" json:"apiTokenWoVersion" yaml:"apiTokenWoVersion"`
	// The authentication method type. Valid values are `coreweave_api_token`. Defaults to `"coreweave_api_token"`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_coreweave_cloud_account#auth_type IntegrationCoreweaveCloudAccount#auth_type}
	AuthType *string `field:"optional" json:"authType" yaml:"authType"`
}

