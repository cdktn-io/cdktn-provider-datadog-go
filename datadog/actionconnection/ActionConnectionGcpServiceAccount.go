// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionconnection


type ActionConnectionGcpServiceAccount struct {
	// Google Cloud service account private key. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#private_key ActionConnection#private_key}
	PrivateKey *string `field:"optional" json:"privateKey" yaml:"privateKey"`
	// AWS Secrets Manager reference for this field.
	//
	// To use it, set `external_secrets_manager` on the connection and omit the literal field. Available only for supported credential tokens on connections that run in Datadog's cloud.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#private_key_aws_secrets_manager ActionConnection#private_key_aws_secrets_manager}
	PrivateKeyAwsSecretsManager *ActionConnectionGcpServiceAccountPrivateKeyAwsSecretsManager `field:"optional" json:"privateKeyAwsSecretsManager" yaml:"privateKeyAwsSecretsManager"`
	// Google Cloud service account email. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#service_account_email ActionConnection#service_account_email}
	ServiceAccountEmail *string `field:"optional" json:"serviceAccountEmail" yaml:"serviceAccountEmail"`
	// AWS Secrets Manager reference for this field.
	//
	// To use it, set `external_secrets_manager` on the connection and omit the literal field. Available only for supported credential tokens on connections that run in Datadog's cloud.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#service_account_email_aws_secrets_manager ActionConnection#service_account_email_aws_secrets_manager}
	ServiceAccountEmailAwsSecretsManager *ActionConnectionGcpServiceAccountServiceAccountEmailAwsSecretsManager `field:"optional" json:"serviceAccountEmailAwsSecretsManager" yaml:"serviceAccountEmailAwsSecretsManager"`
}

