// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationtwilioaccount


type IntegrationTwilioAccountSettings struct {
	// Twilio Account SID that uniquely identifies your Twilio account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_twilio_account#account_sid IntegrationTwilioAccount#account_sid}
	AccountSid *string `field:"required" json:"accountSid" yaml:"accountSid"`
	// When enabled, Twilio phone numbers in the `to` field and SMS message bodies are censored for privacy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_twilio_account#censor_logs IntegrationTwilioAccount#censor_logs}
	CensorLogs interface{} `field:"optional" json:"censorLogs" yaml:"censorLogs"`
}

