// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package deploymentgate


type DeploymentGateRuleOptions struct {
	// Resources to include in faulty deployment detection. Mutually exclusive with excluded_resources.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/deployment_gate#allowed_resources DeploymentGate#allowed_resources}
	AllowedResources *[]*string `field:"optional" json:"allowedResources" yaml:"allowedResources"`
	// The duration for the rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/deployment_gate#duration DeploymentGate#duration}
	Duration *float64 `field:"optional" json:"duration" yaml:"duration"`
	// Resources to exclude from faulty deployment detection. Mutually exclusive with allowed_resources.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/deployment_gate#excluded_resources DeploymentGate#excluded_resources}
	ExcludedResources *[]*string `field:"optional" json:"excludedResources" yaml:"excludedResources"`
	// Fail if a matching monitor group is in NO DATA state (API default: true).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/deployment_gate#fail_on_no_data DeploymentGate#fail_on_no_data}
	FailOnNoData interface{} `field:"optional" json:"failOnNoData" yaml:"failOnNoData"`
	// Fail if no monitor groups are found (API default: false).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/deployment_gate#fail_on_no_groups_found DeploymentGate#fail_on_no_groups_found}
	FailOnNoGroupsFound interface{} `field:"optional" json:"failOnNoGroupsFound" yaml:"failOnNoGroupsFound"`
	// Specific monitors to evaluate. Mutually exclusive with query.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/deployment_gate#monitor_ids DeploymentGate#monitor_ids}
	MonitorIds interface{} `field:"optional" json:"monitorIds" yaml:"monitorIds"`
	// A query that selects the monitors to evaluate. Mutually exclusive with monitor_ids.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/deployment_gate#query DeploymentGate#query}
	Query *string `field:"optional" json:"query" yaml:"query"`
	// Seconds to wait after deployment starts before evaluating monitors (API default: 0).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/deployment_gate#warmup DeploymentGate#warmup}
	Warmup *float64 `field:"optional" json:"warmup" yaml:"warmup"`
}

