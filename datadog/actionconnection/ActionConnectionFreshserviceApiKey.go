// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionconnection


type ActionConnectionFreshserviceApiKey struct {
	// Freshservice API key. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#api_key ActionConnection#api_key}
	ApiKey *string `field:"optional" json:"apiKey" yaml:"apiKey"`
	// AWS Secrets Manager reference for this field.
	//
	// To use it, set `external_secrets_manager` on the connection and omit the literal field. Available only for supported credential tokens on connections that run in Datadog's cloud.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#api_key_aws_secrets_manager ActionConnection#api_key_aws_secrets_manager}
	ApiKeyAwsSecretsManager *ActionConnectionFreshserviceApiKeyApiKeyAwsSecretsManager `field:"optional" json:"apiKeyAwsSecretsManager" yaml:"apiKeyAwsSecretsManager"`
	// Freshservice domain. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#domain ActionConnection#domain}
	Domain *string `field:"optional" json:"domain" yaml:"domain"`
	// AWS Secrets Manager reference for this field.
	//
	// To use it, set `external_secrets_manager` on the connection and omit the literal field. Available only for supported credential tokens on connections that run in Datadog's cloud.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#domain_aws_secrets_manager ActionConnection#domain_aws_secrets_manager}
	DomainAwsSecretsManager *ActionConnectionFreshserviceApiKeyDomainAwsSecretsManager `field:"optional" json:"domainAwsSecretsManager" yaml:"domainAwsSecretsManager"`
}

