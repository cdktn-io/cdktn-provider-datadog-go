// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionconnection


type ActionConnectionVirusTotalApiKey struct {
	// VirusTotal API key. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/action_connection#api_key ActionConnection#api_key}
	ApiKey *string `field:"optional" json:"apiKey" yaml:"apiKey"`
	// AWS Secrets Manager reference for this field.
	//
	// To use it, set `external_secrets_manager` on the connection and omit the literal field. Available only for supported credential tokens on connections that run in Datadog's cloud.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/action_connection#api_key_aws_secrets_manager ActionConnection#api_key_aws_secrets_manager}
	ApiKeyAwsSecretsManager *ActionConnectionVirusTotalApiKeyApiKeyAwsSecretsManager `field:"optional" json:"apiKeyAwsSecretsManager" yaml:"apiKeyAwsSecretsManager"`
}

