// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionconnection


type ActionConnectionCloudflareGlobalApiToken struct {
	// Email address associated with the Cloudflare account. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/action_connection#auth_email ActionConnection#auth_email}
	AuthEmail *string `field:"optional" json:"authEmail" yaml:"authEmail"`
	// AWS Secrets Manager reference for this field.
	//
	// To use it, set `external_secrets_manager` on the connection and omit the literal field. Available only for supported credential tokens on connections that run in Datadog's cloud.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/action_connection#auth_email_aws_secrets_manager ActionConnection#auth_email_aws_secrets_manager}
	AuthEmailAwsSecretsManager *ActionConnectionCloudflareGlobalApiTokenAuthEmailAwsSecretsManager `field:"optional" json:"authEmailAwsSecretsManager" yaml:"authEmailAwsSecretsManager"`
	// Cloudflare global API key. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/action_connection#global_api_key ActionConnection#global_api_key}
	GlobalApiKey *string `field:"optional" json:"globalApiKey" yaml:"globalApiKey"`
	// AWS Secrets Manager reference for this field.
	//
	// To use it, set `external_secrets_manager` on the connection and omit the literal field. Available only for supported credential tokens on connections that run in Datadog's cloud.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/action_connection#global_api_key_aws_secrets_manager ActionConnection#global_api_key_aws_secrets_manager}
	GlobalApiKeyAwsSecretsManager *ActionConnectionCloudflareGlobalApiTokenGlobalApiKeyAwsSecretsManager `field:"optional" json:"globalApiKeyAwsSecretsManager" yaml:"globalApiKeyAwsSecretsManager"`
}

