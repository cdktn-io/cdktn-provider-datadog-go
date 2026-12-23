// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationchatgptenterpriseaccount


type IntegrationChatgptEnterpriseAccountSettings struct {
	// OpenAI API Platform organization ID (`org-...`) that the Costs API uses for your Enterprise usage. This is not the ChatGPT workspace UUID or your Datadog organization ID. A value that does not match `^org-[A-Za-z0-9]+$` is rejected with a `422` response.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_chatgpt_enterprise_account#openai_org_id IntegrationChatgptEnterpriseAccount#openai_org_id}
	OpenaiOrgId *string `field:"required" json:"openaiOrgId" yaml:"openaiOrgId"`
}

