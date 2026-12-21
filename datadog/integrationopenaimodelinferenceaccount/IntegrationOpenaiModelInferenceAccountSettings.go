// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaimodelinferenceaccount


type IntegrationOpenaiModelInferenceAccountSettings struct {
	// Comma-separated list of custom tags applied to the data collected for this account, for example `team:ai,env:prod`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_openai_model_inference_account#custom_tags IntegrationOpenaiModelInferenceAccount#custom_tags}
	CustomTags *string `field:"optional" json:"customTags" yaml:"customTags"`
}

