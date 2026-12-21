// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package observabilitypipeline


type ObservabilityPipelineConfigSourceCrowdstrikeFdr struct {
	// AWS region of the FDR feed's SQS queue and S3 bucket.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#region ObservabilityPipeline#region}
	Region *string `field:"required" json:"region" yaml:"region"`
	// Name of the environment variable or secret that holds the AWS access key ID that CrowdStrike generated for the FDR feed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#access_key_id_key ObservabilityPipeline#access_key_id_key}
	AccessKeyIdKey *string `field:"optional" json:"accessKeyIdKey" yaml:"accessKeyIdKey"`
	// Number of concurrent tasks polling the SQS queue. Defaults to the number of Worker threads.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#client_concurrency ObservabilityPipeline#client_concurrency}
	ClientConcurrency *float64 `field:"optional" json:"clientConcurrency" yaml:"clientConcurrency"`
	// Maximum number of SQS messages to receive per poll. Each message can reference multiple files. Defaults to 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#max_number_of_messages ObservabilityPipeline#max_number_of_messages}
	MaxNumberOfMessages *float64 `field:"optional" json:"maxNumberOfMessages" yaml:"maxNumberOfMessages"`
	// Name of the environment variable or secret that holds the AWS secret access key that CrowdStrike generated for the FDR feed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#secret_access_key_key ObservabilityPipeline#secret_access_key_key}
	SecretAccessKeyKey *string `field:"optional" json:"secretAccessKeyKey" yaml:"secretAccessKeyKey"`
	// tls block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#tls ObservabilityPipeline#tls}
	Tls interface{} `field:"optional" json:"tls" yaml:"tls"`
	// Name of the environment variable or secret that holds the URL of the FDR feed's SQS queue.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#url_key ObservabilityPipeline#url_key}
	UrlKey *string `field:"optional" json:"urlKey" yaml:"urlKey"`
	// Number of seconds a received SQS message is hidden from other consumers.
	//
	// Set it higher than the time needed to download and process the largest FDR file. `0` makes a message visible to other consumers right away, which can cause duplicate logs. Defaults to `600` (10 minutes) for Worker version 2.27.0 and later, and `300` (5 minutes) for earlier supported versions.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#visibility_timeout_secs ObservabilityPipeline#visibility_timeout_secs}
	VisibilityTimeoutSecs *float64 `field:"optional" json:"visibilityTimeoutSecs" yaml:"visibilityTimeoutSecs"`
}

