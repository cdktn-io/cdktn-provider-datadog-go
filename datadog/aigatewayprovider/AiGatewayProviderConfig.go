// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package aigatewayprovider

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type AiGatewayProviderConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// Provider implementation.
	//
	// Use `custom` for an OpenAI-compatible endpoint. Changing it forces a new provider. Valid values are `custom`, `anthropic`, `openai`, `azure_openai`, `bedrock`, `gemini`, `baseten`, `fireworks`, `together`, `typesafe`, `azure_foundry`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_provider#known_provider AiGatewayProvider#known_provider}
	KnownProvider *string `field:"required" json:"knownProvider" yaml:"knownProvider"`
	// Human-readable name of the provider.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_provider#name AiGatewayProvider#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Routing identifier of the provider. Changing it forces a new provider. Must contain only letters, digits, hyphens, and underscores.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_provider#slug AiGatewayProvider#slug}
	Slug *string `field:"required" json:"slug" yaml:"slug"`
	// Multiplier applied to provider costs. Must be greater than 0 and at most 1000000. The API defaults to 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_provider#cost_multiplier AiGatewayProvider#cost_multiplier}
	CostMultiplier *float64 `field:"optional" json:"costMultiplier" yaml:"costMultiplier"`
	// ID of the integration account that holds the vendor credentials. Changing it forces a new provider.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_provider#integration_account_id AiGatewayProvider#integration_account_id}
	IntegrationAccountId *string `field:"optional" json:"integrationAccountId" yaml:"integrationAccountId"`
	// Provider-specific integration settings.
	//
	// The API returns this block for every `custom` provider, so it is computed when unset. Changing any field forces a new provider.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_provider#integration_config AiGatewayProvider#integration_config}
	IntegrationConfig *AiGatewayProviderIntegrationConfig `field:"optional" json:"integrationConfig" yaml:"integrationConfig"`
}

