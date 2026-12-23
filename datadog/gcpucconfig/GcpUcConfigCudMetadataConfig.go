// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package gcpucconfig


type GcpUcConfigCudMetadataConfig struct {
	// The BigQuery dataset ID of the CUD metadata export.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/gcp_uc_config#dataset_id GcpUcConfig#dataset_id}
	DatasetId *string `field:"required" json:"datasetId" yaml:"datasetId"`
	// The Google Cloud project ID of the CUD metadata export.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/gcp_uc_config#project_id GcpUcConfig#project_id}
	ProjectId *string `field:"required" json:"projectId" yaml:"projectId"`
	// The BigQuery table ID of the CUD metadata export. Google Cloud names it `cud_subscriptions_export`. Valid values are `cud_subscriptions_export`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/gcp_uc_config#table_id GcpUcConfig#table_id}
	TableId *string `field:"required" json:"tableId" yaml:"tableId"`
}

