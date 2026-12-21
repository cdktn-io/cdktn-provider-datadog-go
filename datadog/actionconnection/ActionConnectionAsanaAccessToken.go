// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionconnection


type ActionConnectionAsanaAccessToken struct {
	// Asana access token. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#access_token ActionConnection#access_token}
	AccessToken *string `field:"optional" json:"accessToken" yaml:"accessToken"`
	// AWS Secrets Manager reference for this field.
	//
	// To use it, set `external_secrets_manager` on the connection and omit the literal field. Available only for supported credential tokens on connections that run in Datadog's cloud.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#access_token_aws_secrets_manager ActionConnection#access_token_aws_secrets_manager}
	AccessTokenAwsSecretsManager *ActionConnectionAsanaAccessTokenAccessTokenAwsSecretsManager `field:"optional" json:"accessTokenAwsSecretsManager" yaml:"accessTokenAwsSecretsManager"`
}

