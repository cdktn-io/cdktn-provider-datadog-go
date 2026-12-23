// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionconnection


type ActionConnectionOktaApiToken struct {
	// Okta API token. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/action_connection#api_token ActionConnection#api_token}
	ApiToken *string `field:"optional" json:"apiToken" yaml:"apiToken"`
	// AWS Secrets Manager reference for this field.
	//
	// To use it, set `external_secrets_manager` on the connection and omit the literal field. Available only for supported credential tokens on connections that run in Datadog's cloud.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/action_connection#api_token_aws_secrets_manager ActionConnection#api_token_aws_secrets_manager}
	ApiTokenAwsSecretsManager *ActionConnectionOktaApiTokenApiTokenAwsSecretsManager `field:"optional" json:"apiTokenAwsSecretsManager" yaml:"apiTokenAwsSecretsManager"`
	// Okta domain. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/action_connection#domain ActionConnection#domain}
	Domain *string `field:"optional" json:"domain" yaml:"domain"`
	// AWS Secrets Manager reference for this field.
	//
	// To use it, set `external_secrets_manager` on the connection and omit the literal field. Available only for supported credential tokens on connections that run in Datadog's cloud.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/action_connection#domain_aws_secrets_manager ActionConnection#domain_aws_secrets_manager}
	DomainAwsSecretsManager *ActionConnectionOktaApiTokenDomainAwsSecretsManager `field:"optional" json:"domainAwsSecretsManager" yaml:"domainAwsSecretsManager"`
}

