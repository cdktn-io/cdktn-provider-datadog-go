// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package aigatewayprovider


type AiGatewayProviderIntegrationConfig struct {
	// AWS region, for `bedrock` providers.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_provider#bedrock_region AiGatewayProvider#bedrock_region}
	BedrockRegion *string `field:"optional" json:"bedrockRegion" yaml:"bedrockRegion"`
	// Azure AI Foundry project name, for `azure_foundry` providers.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_provider#foundry_project AiGatewayProvider#foundry_project}
	FoundryProject *string `field:"optional" json:"foundryProject" yaml:"foundryProject"`
	// ARM resource ID of the Azure AI Foundry resource, for `azure_foundry` providers.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_provider#foundry_resource_id AiGatewayProvider#foundry_resource_id}
	FoundryResourceId *string `field:"optional" json:"foundryResourceId" yaml:"foundryResourceId"`
	// GCP location, for `gemini` providers.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_provider#location AiGatewayProvider#location}
	Location *string `field:"optional" json:"location" yaml:"location"`
	// GCP project ID, for `gemini` providers.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_provider#project_id AiGatewayProvider#project_id}
	ProjectId *string `field:"optional" json:"projectId" yaml:"projectId"`
	// Operations that a `custom` provider discovered and manually added models support. The API defaults to `OPENAI_CHAT_COMPLETIONS`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_provider#supported_operations AiGatewayProvider#supported_operations}
	SupportedOperations *[]*string `field:"optional" json:"supportedOperations" yaml:"supportedOperations"`
}

