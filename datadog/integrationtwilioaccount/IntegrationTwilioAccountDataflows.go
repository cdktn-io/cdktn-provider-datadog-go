// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationtwilioaccount


type IntegrationTwilioAccountDataflows struct {
	// Twilio Alert resource logs, which detail the errors and warnings raised when Twilio makes a webhook request to your server or when your application calls the Twilio REST API.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_twilio_account#twilio_alerts_logs IntegrationTwilioAccount#twilio_alerts_logs}
	TwilioAlertsLogs *IntegrationTwilioAccountDataflowsTwilioAlertsLogs `field:"optional" json:"twilioAlertsLogs" yaml:"twilioAlertsLogs"`
	// Twilio Call Summary resource logs, covering the metadata and performance of the calls made from your Twilio account.
	//
	// Requires Voice Insights Advanced Features to be enabled on the Twilio account; without it this dataflow collects no data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_twilio_account#twilio_call_summaries_logs IntegrationTwilioAccount#twilio_call_summaries_logs}
	TwilioCallSummariesLogs *IntegrationTwilioAccountDataflowsTwilioCallSummariesLogs `field:"optional" json:"twilioCallSummariesLogs" yaml:"twilioCallSummariesLogs"`
	// Your Twilio cost data, so that Twilio spend can be broken down and attributed in [Cloud Cost Management](https://docs.datadoghq.com/cloud_cost_management/).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_twilio_account#twilio_cloud_cost_metrics IntegrationTwilioAccount#twilio_cloud_cost_metrics}
	TwilioCloudCostMetrics *IntegrationTwilioAccountDataflowsTwilioCloudCostMetrics `field:"optional" json:"twilioCloudCostMetrics" yaml:"twilioCloudCostMetrics"`
	// Twilio Event resource logs, which record virtually every action taken in your Twilio account, such as provisioning a phone number, changing account security settings, or deleting a recording.
	//
	// Actions are recorded whether they came from the REST API, a user in the Twilio Console, or Twilio itself. [Cloud SIEM](https://docs.datadoghq.com/security/cloud_siem/) analyzes and correlates these logs to detect threats in real time.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_twilio_account#twilio_events_logs IntegrationTwilioAccount#twilio_events_logs}
	TwilioEventsLogs *IntegrationTwilioAccountDataflowsTwilioEventsLogs `field:"optional" json:"twilioEventsLogs" yaml:"twilioEventsLogs"`
	// Twilio Message resource logs for inbound and outbound messages, used to track delivery and troubleshoot message errors.
	//
	// A log is produced when you send a message through the REST API, when Twilio executes a TwiML instruction, and when someone messages one of your Twilio numbers or channel addresses. Message bodies are never collected.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_twilio_account#twilio_messages_logs IntegrationTwilioAccount#twilio_messages_logs}
	TwilioMessagesLogs *IntegrationTwilioAccountDataflowsTwilioMessagesLogs `field:"optional" json:"twilioMessagesLogs" yaml:"twilioMessagesLogs"`
}

