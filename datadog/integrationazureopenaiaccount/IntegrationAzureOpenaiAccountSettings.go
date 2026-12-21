// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationazureopenaiaccount


type IntegrationAzureOpenaiAccountSettings struct {
	// Name of the Azure OpenAI model deployment that Datadog calls for evaluations. The deployed model must support structured output.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_azure_openai_account#deployment_id IntegrationAzureOpenaiAccount#deployment_id}
	DeploymentId *string `field:"required" json:"deploymentId" yaml:"deploymentId"`
	// Azure OpenAI API version used, as in the `api-version` query parameter of the deployment's Target URI.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_azure_openai_account#model_version IntegrationAzureOpenaiAccount#model_version}
	ModelVersion *string `field:"required" json:"modelVersion" yaml:"modelVersion"`
	// Name of the Azure OpenAI resource, as in `https://<resource-name>.openai.azure.com`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_azure_openai_account#resource_id IntegrationAzureOpenaiAccount#resource_id}
	ResourceId *string `field:"required" json:"resourceId" yaml:"resourceId"`
}

