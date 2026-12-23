// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationnebiuscloudaccount


type IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettings struct {
	// ID of the Nebius Object Storage access key used to read the cost export bucket.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_nebius_cloud_account#access_key_id IntegrationNebiusCloudAccount#access_key_id}
	AccessKeyId *string `field:"optional" json:"accessKeyId" yaml:"accessKeyId"`
	// Secret access key for the access key ID.
	//
	// Required when this dataflow is enabled. Omit it on update to keep the stored one; an empty string is rejected with a `422` response. Conflicts with `access_key_secret_wo`. Prefer `access_key_secret_wo`, which Terraform 1.11+ keeps out of state; this attribute is stored in Terraform state.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_nebius_cloud_account#access_key_secret IntegrationNebiusCloudAccount#access_key_secret}
	AccessKeySecret *string `field:"optional" json:"accessKeySecret" yaml:"accessKeySecret"`
	// Secret access key for the access key ID.
	//
	// Required when this dataflow is enabled. Omit it on update to keep the stored one; an empty string is rejected with a `422` response. This write-only value is not stored in Terraform state. Requires Terraform 1.11+.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_nebius_cloud_account#access_key_secret_wo IntegrationNebiusCloudAccount#access_key_secret_wo}
	AccessKeySecretWo *string `field:"optional" json:"accessKeySecretWo" yaml:"accessKeySecretWo"`
	// Version trigger for access_key_secret_wo rotation. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_nebius_cloud_account#access_key_secret_wo_version IntegrationNebiusCloudAccount#access_key_secret_wo_version}
	AccessKeySecretWoVersion *string `field:"optional" json:"accessKeySecretWoVersion" yaml:"accessKeySecretWoVersion"`
	// Name of the Nebius Object Storage bucket holding the cost export.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_nebius_cloud_account#bucket_name IntegrationNebiusCloudAccount#bucket_name}
	BucketName *string `field:"optional" json:"bucketName" yaml:"bucketName"`
	// Prefix path within the bucket that locates the cost export.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_nebius_cloud_account#bucket_prefix_path IntegrationNebiusCloudAccount#bucket_prefix_path}
	BucketPrefixPath *string `field:"optional" json:"bucketPrefixPath" yaml:"bucketPrefixPath"`
	// Region of the Nebius Object Storage bucket, such as `eu-north1`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_nebius_cloud_account#bucket_region IntegrationNebiusCloudAccount#bucket_region}
	BucketRegion *string `field:"optional" json:"bucketRegion" yaml:"bucketRegion"`
}

