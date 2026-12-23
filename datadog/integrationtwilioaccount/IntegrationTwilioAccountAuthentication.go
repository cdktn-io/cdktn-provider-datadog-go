// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationtwilioaccount


type IntegrationTwilioAccountAuthentication struct {
	// The basic authentication method and username configured on the account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_twilio_account#twilio_integration_account_basic_auth IntegrationTwilioAccount#twilio_integration_account_basic_auth}
	TwilioIntegrationAccountBasicAuth *IntegrationTwilioAccountAuthenticationTwilioIntegrationAccountBasicAuth `field:"optional" json:"twilioIntegrationAccountBasicAuth" yaml:"twilioIntegrationAccountBasicAuth"`
}

