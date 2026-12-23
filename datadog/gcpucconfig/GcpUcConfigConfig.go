// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package gcpucconfig

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type GcpUcConfigConfig struct {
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
	// The Google Cloud account ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/gcp_uc_config#billing_account_id GcpUcConfig#billing_account_id}
	BillingAccountId *string `field:"required" json:"billingAccountId" yaml:"billingAccountId"`
	// The Google Cloud bucket name used to store the Usage Cost export.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/gcp_uc_config#bucket_name GcpUcConfig#bucket_name}
	BucketName *string `field:"required" json:"bucketName" yaml:"bucketName"`
	// The export dataset name used for the Google Cloud Usage Cost report.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/gcp_uc_config#export_dataset_name GcpUcConfig#export_dataset_name}
	ExportDatasetName *string `field:"required" json:"exportDatasetName" yaml:"exportDatasetName"`
	// The name of the Google Cloud Usage Cost report.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/gcp_uc_config#export_project_name GcpUcConfig#export_project_name}
	ExportProjectName *string `field:"required" json:"exportProjectName" yaml:"exportProjectName"`
	// The unique Google Cloud service account email.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/gcp_uc_config#service_account GcpUcConfig#service_account}
	ServiceAccount *string `field:"required" json:"serviceAccount" yaml:"serviceAccount"`
	// The BigQuery table Datadog reads the Google Cloud committed use discount (CUD) metadata export from.
	//
	// Adding, changing, or removing it updates the account in place. Removing it turns the CUD metadata export off. A CUD metadata config set outside Terraform (for example in the Datadog UI) is ignored until it is declared here or the resource is imported. When the account is replaced, a CUD metadata config set outside Terraform is dropped unless it is declared here. Not available on the Government sites (US1-FED and US2-FED).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/gcp_uc_config#cud_metadata_config GcpUcConfig#cud_metadata_config}
	CudMetadataConfig *GcpUcConfigCudMetadataConfig `field:"optional" json:"cudMetadataConfig" yaml:"cudMetadataConfig"`
	// The export prefix used for the Google Cloud Usage Cost report.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/gcp_uc_config#export_prefix GcpUcConfig#export_prefix}
	ExportPrefix *string `field:"optional" json:"exportPrefix" yaml:"exportPrefix"`
}

