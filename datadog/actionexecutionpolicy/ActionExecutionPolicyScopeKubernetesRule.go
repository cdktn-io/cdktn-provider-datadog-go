// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionexecutionpolicy


type ActionExecutionPolicyScopeKubernetesRule struct {
	// The Kubernetes namespaces this rule applies to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/action_execution_policy#target_namespaces ActionExecutionPolicy#target_namespaces}
	TargetNamespaces *[]*string `field:"required" json:"targetNamespaces" yaml:"targetNamespaces"`
}

