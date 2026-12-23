// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationtwilioaccount


type IntegrationTwilioAccountAuthenticationTwilioIntegrationAccountBasicAuth struct {
	// Non-secret username or public identifier for the credential pair.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_twilio_account#username IntegrationTwilioAccount#username}
	Username *string `field:"required" json:"username" yaml:"username"`
	// The authentication method type. Valid values are `basic`. Defaults to `"basic"`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_twilio_account#auth_type IntegrationTwilioAccount#auth_type}
	AuthType *string `field:"optional" json:"authType" yaml:"authType"`
	// Secret password or private key.
	//
	// Exactly one of `password` or `password_wo` must be set. Prefer `password_wo`, which Terraform 1.11+ keeps out of state; this attribute is stored in Terraform state.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_twilio_account#password IntegrationTwilioAccount#password}
	Password *string `field:"optional" json:"password" yaml:"password"`
	// Secret password or private key. This write-only value is not stored in Terraform state. Requires Terraform 1.11+.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_twilio_account#password_wo IntegrationTwilioAccount#password_wo}
	PasswordWo *string `field:"optional" json:"passwordWo" yaml:"passwordWo"`
	// Version trigger for password_wo rotation. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_twilio_account#password_wo_version IntegrationTwilioAccount#password_wo_version}
	PasswordWoVersion *string `field:"optional" json:"passwordWoVersion" yaml:"passwordWoVersion"`
}

