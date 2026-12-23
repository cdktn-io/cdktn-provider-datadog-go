// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationelasticcloudaccount


type IntegrationElasticCloudAccountDataflows struct {
	// Primary shard metrics broken down per index, rather than aggregated across the cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_elastic_cloud_account#elastic_cloud_detailed_index_stats IntegrationElasticCloudAccount#elastic_cloud_detailed_index_stats}
	ElasticCloudDetailedIndexStats *IntegrationElasticCloudAccountDataflowsElasticCloudDetailedIndexStats `field:"optional" json:"elasticCloudDetailedIndexStats" yaml:"elasticCloudDetailedIndexStats"`
	// Metrics for individual indices. Only the indices granted to the role of the user in `authentication` are collected.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_elastic_cloud_account#elastic_cloud_index_stats IntegrationElasticCloudAccount#elastic_cloud_index_stats}
	ElasticCloudIndexStats *IntegrationElasticCloudAccountDataflowsElasticCloudIndexStats `field:"optional" json:"elasticCloudIndexStats" yaml:"elasticCloudIndexStats"`
	// Metrics for cluster-level changes that have been submitted but not yet executed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_elastic_cloud_account#elastic_cloud_pending_task_stats IntegrationElasticCloudAccount#elastic_cloud_pending_task_stats}
	ElasticCloudPendingTaskStats *IntegrationElasticCloudAccountDataflowsElasticCloudPendingTaskStats `field:"optional" json:"elasticCloudPendingTaskStats" yaml:"elasticCloudPendingTaskStats"`
	// Tolerance for slow primary shard requests, keeping the rest of the collection running when a primary shard request times out instead of failing the run.
	//
	// Only has an effect alongside `elastic-cloud-primary-shard-stats`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_elastic_cloud_account#elastic_cloud_primary_shard_graceful_timeout IntegrationElasticCloudAccount#elastic_cloud_primary_shard_graceful_timeout}
	ElasticCloudPrimaryShardGracefulTimeout *IntegrationElasticCloudAccountDataflowsElasticCloudPrimaryShardGracefulTimeout `field:"optional" json:"elasticCloudPrimaryShardGracefulTimeout" yaml:"elasticCloudPrimaryShardGracefulTimeout"`
	// Metrics covering only the cluster's primary shards.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_elastic_cloud_account#elastic_cloud_primary_shard_stats IntegrationElasticCloudAccount#elastic_cloud_primary_shard_stats}
	ElasticCloudPrimaryShardStats *IntegrationElasticCloudAccountDataflowsElasticCloudPrimaryShardStats `field:"optional" json:"elasticCloudPrimaryShardStats" yaml:"elasticCloudPrimaryShardStats"`
	// Metrics for how many shards are allocated to each data node, and the disk space they use.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_elastic_cloud_account#elastic_cloud_shard_allocation_stats IntegrationElasticCloudAccount#elastic_cloud_shard_allocation_stats}
	ElasticCloudShardAllocationStats *IntegrationElasticCloudAccountDataflowsElasticCloudShardAllocationStats `field:"optional" json:"elasticCloudShardAllocationStats" yaml:"elasticCloudShardAllocationStats"`
	// Metrics about the actions taken by snapshot lifecycle management.
	//
	// Requires the `read_slm` Elasticsearch cluster privilege on the role of the user in `authentication`; without it this dataflow collects no data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_elastic_cloud_account#elastic_cloud_slm_stats IntegrationElasticCloudAccount#elastic_cloud_slm_stats}
	ElasticCloudSlmStats *IntegrationElasticCloudAccountDataflowsElasticCloudSlmStats `field:"optional" json:"elasticCloudSlmStats" yaml:"elasticCloudSlmStats"`
}

