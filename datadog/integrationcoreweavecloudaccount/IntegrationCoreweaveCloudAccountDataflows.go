// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationcoreweavecloudaccount


type IntegrationCoreweaveCloudAccountDataflows struct {
	// Service logs for CoreWeave-managed components in each CoreWeave region: the CKS control plane (such as `kube-apiserver` and `etcd`), CoreWeave add-on services in the `cw-*` and `kube-system` namespaces, SUNK, and node system logs such as `kubelet` and `containerd`.
	//
	// Logs from your own workloads and Kubernetes audit logs are not collected. Logs are sent with `source:coreweave`, with CoreWeave log labels such as `namespace`, `app`, and `systemd_unit` added as tags.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_coreweave_cloud_account#coreweave_cloud_logs IntegrationCoreweaveCloudAccount#coreweave_cloud_logs}
	CoreweaveCloudLogs *IntegrationCoreweaveCloudAccountDataflowsCoreweaveCloudLogs `field:"optional" json:"coreweaveCloudLogs" yaml:"coreweaveCloudLogs"`
	// Metrics from your CoreWeave organization: CoreWeave service metrics collected through its PromQL-compatible Prometheus endpoint, plus the `coreweave.*` namespaces from CoreWeave products such as Kubernetes, Database, Distributed File Storage, Inference, and Object Storage. Compute metrics (`coreweave.bare_metal`, `coreweave.gpu`, `coreweave.nccl`, and `coreweave.node`) are in Preview. Container metrics are not collected; install the Datadog Agent on your clusters for those.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_coreweave_cloud_account#coreweave_cloud_metrics IntegrationCoreweaveCloudAccount#coreweave_cloud_metrics}
	CoreweaveCloudMetrics *IntegrationCoreweaveCloudAccountDataflowsCoreweaveCloudMetrics `field:"optional" json:"coreweaveCloudMetrics" yaml:"coreweaveCloudMetrics"`
}

