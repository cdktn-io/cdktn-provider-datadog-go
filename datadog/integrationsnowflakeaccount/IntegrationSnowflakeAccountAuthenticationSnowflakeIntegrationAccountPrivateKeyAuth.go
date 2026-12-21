// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationsnowflakeaccount


type IntegrationSnowflakeAccountAuthenticationSnowflakeIntegrationAccountPrivateKeyAuth struct {
	// Name that distinguishes this private key from other keys in Datadog.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#private_key_name IntegrationSnowflakeAccount#private_key_name}
	PrivateKeyName *string `field:"required" json:"privateKeyName" yaml:"privateKeyName"`
	// The authentication method type. Valid values are `snowflake_private_key`. Defaults to `"snowflake_private_key"`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#auth_type IntegrationSnowflakeAccount#auth_type}
	AuthType *string `field:"optional" json:"authType" yaml:"authType"`
	// The private key, in PEM format.
	//
	// Exactly one of `private_key` or `private_key_wo` must be set. Prefer `private_key_wo`, which Terraform 1.11+ keeps out of state; this attribute is stored in Terraform state.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#private_key IntegrationSnowflakeAccount#private_key}
	PrivateKey *string `field:"optional" json:"privateKey" yaml:"privateKey"`
	// Passphrase that decrypts the private key.
	//
	// Provide it only when the key is encrypted. Conflicts with `private_key_passphrase_wo`. Prefer `private_key_passphrase_wo`, which Terraform 1.11+ keeps out of state; this attribute is stored in Terraform state.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#private_key_passphrase IntegrationSnowflakeAccount#private_key_passphrase}
	PrivateKeyPassphrase *string `field:"optional" json:"privateKeyPassphrase" yaml:"privateKeyPassphrase"`
	// Passphrase that decrypts the private key.
	//
	// Provide it only when the key is encrypted. This write-only value is not stored in Terraform state. Requires Terraform 1.11+.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#private_key_passphrase_wo IntegrationSnowflakeAccount#private_key_passphrase_wo}
	PrivateKeyPassphraseWo *string `field:"optional" json:"privateKeyPassphraseWo" yaml:"privateKeyPassphraseWo"`
	// Version trigger for private_key_passphrase_wo rotation. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#private_key_passphrase_wo_version IntegrationSnowflakeAccount#private_key_passphrase_wo_version}
	PrivateKeyPassphraseWoVersion *string `field:"optional" json:"privateKeyPassphraseWoVersion" yaml:"privateKeyPassphraseWoVersion"`
	// The private key, in PEM format. This write-only value is not stored in Terraform state. Requires Terraform 1.11+.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#private_key_wo IntegrationSnowflakeAccount#private_key_wo}
	PrivateKeyWo *string `field:"optional" json:"privateKeyWo" yaml:"privateKeyWo"`
	// Version trigger for private_key_wo rotation. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#private_key_wo_version IntegrationSnowflakeAccount#private_key_wo_version}
	PrivateKeyWoVersion *string `field:"optional" json:"privateKeyWoVersion" yaml:"privateKeyWoVersion"`
}

