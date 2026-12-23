// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package usagequota

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type UsageQuotaConfig struct {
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
	// Whether the quota blocks usage. Setting false clears pending limits.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/usage_quota#enforced UsageQuota#enforced}
	Enforced interface{} `field:"required" json:"enforced" yaml:"enforced"`
	// Product-specific namespace.
	//
	// See the [Usage Quotas API documentation](https://docs.datadoghq.com/api/latest/usage-metering/create-or-update-usage-quotas/) for supported namespaces. Changing this value replaces the quota. Must be nonempty and contain no whitespace or slash.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/usage_quota#quota_namespace UsageQuota#quota_namespace}
	QuotaNamespace *string `field:"required" json:"quotaNamespace" yaml:"quotaNamespace"`
	// Usage limit, as a non-negative whole number of usage units.
	//
	// For `ai_credits`, the unit is credits per UTC calendar month. Imported legacy fractional values are preserved in state, but configuration requires a whole number.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/usage_quota#usage_limit UsageQuota#usage_limit}
	UsageLimit *float64 `field:"required" json:"usageLimit" yaml:"usageLimit"`
	// Namespace-specific scope.
	//
	// See the [Usage Quotas API documentation](https://docs.datadoghq.com/api/latest/usage-metering/create-or-update-usage-quotas/) for supported scopes. Omit for an organization-wide quota. Use `*` as the value for a default scope. Changing the scope replaces the quota. To avoid unplanned replacements, use scope values that consistently identify the same user, role, or team across runs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/usage_quota#scope UsageQuota#scope}
	Scope *map[string]*string `field:"optional" json:"scope" yaml:"scope"`
}

