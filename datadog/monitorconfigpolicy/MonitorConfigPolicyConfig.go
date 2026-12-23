// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitorconfigpolicy

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type MonitorConfigPolicyConfig struct {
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
	// The monitor config policy type Valid values are `tag`, `downtime`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/monitor_config_policy#policy_type MonitorConfigPolicy#policy_type}
	PolicyType *string `field:"required" json:"policyType" yaml:"policyType"`
	// downtime_policy block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/monitor_config_policy#downtime_policy MonitorConfigPolicy#downtime_policy}
	DowntimePolicy *MonitorConfigPolicyDowntimePolicy `field:"optional" json:"downtimePolicy" yaml:"downtimePolicy"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/monitor_config_policy#id MonitorConfigPolicy#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// tag_policy block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/monitor_config_policy#tag_policy MonitorConfigPolicy#tag_policy}
	TagPolicy *MonitorConfigPolicyTagPolicy `field:"optional" json:"tagPolicy" yaml:"tagPolicy"`
}

