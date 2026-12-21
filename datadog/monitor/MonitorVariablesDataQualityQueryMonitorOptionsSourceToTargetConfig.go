// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor


type MonitorVariablesDataQualityQueryMonitorOptionsSourceToTargetConfig struct {
	// How the difference between the source and target measures is computed. Valid values are `absolute`, `diff_percent`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#diff_type Monitor#diff_type}
	DiffType *string `field:"required" json:"diffType" yaml:"diffType"`
	// Type of the data entities being compared.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#entity_type Monitor#entity_type}
	EntityType *string `field:"required" json:"entityType" yaml:"entityType"`
	// source block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#source Monitor#source}
	Source *MonitorVariablesDataQualityQueryMonitorOptionsSourceToTargetConfigSource `field:"required" json:"source" yaml:"source"`
	// target block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor#target Monitor#target}
	Target *MonitorVariablesDataQualityQueryMonitorOptionsSourceToTargetConfigTarget `field:"required" json:"target" yaml:"target"`
}

