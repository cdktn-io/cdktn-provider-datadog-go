// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionconnection


type ActionConnectionConfigCatSdkKey struct {
	// ConfigCat Public Management API password. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#api_password ActionConnection#api_password}
	ApiPassword *string `field:"optional" json:"apiPassword" yaml:"apiPassword"`
	// AWS Secrets Manager reference for this field.
	//
	// To use it, set `external_secrets_manager` on the connection and omit the literal field. Available only for supported credential tokens on connections that run in Datadog's cloud.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#api_password_aws_secrets_manager ActionConnection#api_password_aws_secrets_manager}
	ApiPasswordAwsSecretsManager *ActionConnectionConfigCatSdkKeyApiPasswordAwsSecretsManager `field:"optional" json:"apiPasswordAwsSecretsManager" yaml:"apiPasswordAwsSecretsManager"`
	// ConfigCat Public Management API username. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#api_username ActionConnection#api_username}
	ApiUsername *string `field:"optional" json:"apiUsername" yaml:"apiUsername"`
	// AWS Secrets Manager reference for this field.
	//
	// To use it, set `external_secrets_manager` on the connection and omit the literal field. Available only for supported credential tokens on connections that run in Datadog's cloud.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#api_username_aws_secrets_manager ActionConnection#api_username_aws_secrets_manager}
	ApiUsernameAwsSecretsManager *ActionConnectionConfigCatSdkKeyApiUsernameAwsSecretsManager `field:"optional" json:"apiUsernameAwsSecretsManager" yaml:"apiUsernameAwsSecretsManager"`
	// ConfigCat SDK key. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#sdk_key ActionConnection#sdk_key}
	SdkKey *string `field:"optional" json:"sdkKey" yaml:"sdkKey"`
	// AWS Secrets Manager reference for this field.
	//
	// To use it, set `external_secrets_manager` on the connection and omit the literal field. Available only for supported credential tokens on connections that run in Datadog's cloud.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#sdk_key_aws_secrets_manager ActionConnection#sdk_key_aws_secrets_manager}
	SdkKeyAwsSecretsManager *ActionConnectionConfigCatSdkKeySdkKeyAwsSecretsManager `field:"optional" json:"sdkKeyAwsSecretsManager" yaml:"sdkKeyAwsSecretsManager"`
}

