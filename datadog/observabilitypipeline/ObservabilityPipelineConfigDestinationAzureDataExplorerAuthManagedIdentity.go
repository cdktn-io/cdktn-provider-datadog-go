// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package observabilitypipeline


type ObservabilityPipelineConfigDestinationAzureDataExplorerAuthManagedIdentity struct {
	// The ID of the user-assigned managed identity. If omitted, the system-assigned managed identity is used.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#user_assigned_managed_identity_id ObservabilityPipeline#user_assigned_managed_identity_id}
	UserAssignedManagedIdentityId *string `field:"optional" json:"userAssignedManagedIdentityId" yaml:"userAssignedManagedIdentityId"`
	// The type of the user-assigned managed identity ID.
	//
	// Valid values are `client_id`, `object_id`, and `resource_id`. Valid values are `client_id`, `object_id`, `resource_id`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#user_assigned_managed_identity_id_type ObservabilityPipeline#user_assigned_managed_identity_id_type}
	UserAssignedManagedIdentityIdType *string `field:"optional" json:"userAssignedManagedIdentityIdType" yaml:"userAssignedManagedIdentityIdType"`
}

