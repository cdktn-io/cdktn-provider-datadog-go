// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionconnection


type ActionConnectionServiceNowBasicAuth struct {
	// ServiceNow instance. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#instance ActionConnection#instance}
	Instance *string `field:"optional" json:"instance" yaml:"instance"`
	// AWS Secrets Manager reference for this field.
	//
	// To use it, set `external_secrets_manager` on the connection and omit the literal field. Available only for supported credential tokens on connections that run in Datadog's cloud.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#instance_aws_secrets_manager ActionConnection#instance_aws_secrets_manager}
	InstanceAwsSecretsManager *ActionConnectionServiceNowBasicAuthInstanceAwsSecretsManager `field:"optional" json:"instanceAwsSecretsManager" yaml:"instanceAwsSecretsManager"`
	// ServiceNow password. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#password ActionConnection#password}
	Password *string `field:"optional" json:"password" yaml:"password"`
	// AWS Secrets Manager reference for this field.
	//
	// To use it, set `external_secrets_manager` on the connection and omit the literal field. Available only for supported credential tokens on connections that run in Datadog's cloud.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#password_aws_secrets_manager ActionConnection#password_aws_secrets_manager}
	PasswordAwsSecretsManager *ActionConnectionServiceNowBasicAuthPasswordAwsSecretsManager `field:"optional" json:"passwordAwsSecretsManager" yaml:"passwordAwsSecretsManager"`
	// ServiceNow username. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#username ActionConnection#username}
	Username *string `field:"optional" json:"username" yaml:"username"`
	// AWS Secrets Manager reference for this field.
	//
	// To use it, set `external_secrets_manager` on the connection and omit the literal field. Available only for supported credential tokens on connections that run in Datadog's cloud.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#username_aws_secrets_manager ActionConnection#username_aws_secrets_manager}
	UsernameAwsSecretsManager *ActionConnectionServiceNowBasicAuthUsernameAwsSecretsManager `field:"optional" json:"usernameAwsSecretsManager" yaml:"usernameAwsSecretsManager"`
}

