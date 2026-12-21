// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionconnection


type ActionConnectionDatadogApiKey struct {
	// Datadog API key. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#api_key ActionConnection#api_key}
	ApiKey *string `field:"optional" json:"apiKey" yaml:"apiKey"`
	// AWS Secrets Manager reference for this field.
	//
	// To use it, set `external_secrets_manager` on the connection and omit the literal field. Available only for supported credential tokens on connections that run in Datadog's cloud.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#api_key_aws_secrets_manager ActionConnection#api_key_aws_secrets_manager}
	ApiKeyAwsSecretsManager *ActionConnectionDatadogApiKeyApiKeyAwsSecretsManager `field:"optional" json:"apiKeyAwsSecretsManager" yaml:"apiKeyAwsSecretsManager"`
	// Datadog application key. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#app_key ActionConnection#app_key}
	AppKey *string `field:"optional" json:"appKey" yaml:"appKey"`
	// AWS Secrets Manager reference for this field.
	//
	// To use it, set `external_secrets_manager` on the connection and omit the literal field. Available only for supported credential tokens on connections that run in Datadog's cloud.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#app_key_aws_secrets_manager ActionConnection#app_key_aws_secrets_manager}
	AppKeyAwsSecretsManager *ActionConnectionDatadogApiKeyAppKeyAwsSecretsManager `field:"optional" json:"appKeyAwsSecretsManager" yaml:"appKeyAwsSecretsManager"`
	// Datadog site data center. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#datacenter ActionConnection#datacenter}
	Datacenter *string `field:"optional" json:"datacenter" yaml:"datacenter"`
	// AWS Secrets Manager reference for this field.
	//
	// To use it, set `external_secrets_manager` on the connection and omit the literal field. Available only for supported credential tokens on connections that run in Datadog's cloud.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#datacenter_aws_secrets_manager ActionConnection#datacenter_aws_secrets_manager}
	DatacenterAwsSecretsManager *ActionConnectionDatadogApiKeyDatacenterAwsSecretsManager `field:"optional" json:"datacenterAwsSecretsManager" yaml:"datacenterAwsSecretsManager"`
	// Custom subdomain used for URLs generated with this connection. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#subdomain ActionConnection#subdomain}
	Subdomain *string `field:"optional" json:"subdomain" yaml:"subdomain"`
	// AWS Secrets Manager reference for this field.
	//
	// To use it, set `external_secrets_manager` on the connection and omit the literal field. Available only for supported credential tokens on connections that run in Datadog's cloud.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#subdomain_aws_secrets_manager ActionConnection#subdomain_aws_secrets_manager}
	SubdomainAwsSecretsManager *ActionConnectionDatadogApiKeySubdomainAwsSecretsManager `field:"optional" json:"subdomainAwsSecretsManager" yaml:"subdomainAwsSecretsManager"`
}

