// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package aigatewaybudget

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type AiGatewayBudgetConfig struct {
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
	// Spend allowed per period, in microcents: one US dollar is 100,000,000 microcents.
	//
	// A change applies from the next period unless `apply_to_current_period` is `true`. Value must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_budget#capacity_microcents AiGatewayBudget#capacity_microcents}
	CapacityMicrocents *float64 `field:"required" json:"capacityMicrocents" yaml:"capacityMicrocents"`
	// Whether the budget rejects requests over its capacity (`BLOCK`) or only notifies (`NOTIFY`). Valid values are `BLOCK`, `NOTIFY`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_budget#enforcement AiGatewayBudget#enforcement}
	Enforcement *string `field:"required" json:"enforcement" yaml:"enforcement"`
	// Name of the budget. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_budget#name AiGatewayBudget#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// UTC accounting period of the budget. Changing it replaces the budget. Valid values are `DAILY`, `WEEKLY`, `MONTHLY`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_budget#window_policy AiGatewayBudget#window_policy}
	WindowPolicy *string `field:"required" json:"windowPolicy" yaml:"windowPolicy"`
	// Whether a change to `capacity_microcents` also applies to the current period.
	//
	// When `false`, the current period keeps its capacity. Not supported for budgets with a `selector`. Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_budget#apply_to_current_period AiGatewayBudget#apply_to_current_period}
	ApplyToCurrentPeriod interface{} `field:"optional" json:"applyToCurrentPeriod" yaml:"applyToCurrentPeriod"`
	// Whether the budget is active. Defaults to `true`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_budget#enabled AiGatewayBudget#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// Dimension rules that make this budget a template budget.
	//
	// Each combination of values for the dimensions with `per_value = true` gets its own budget instance, and each request counts toward the instance that matches its values. Changing it replaces the budget.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_budget#selector AiGatewayBudget#selector}
	Selector interface{} `field:"optional" json:"selector" yaml:"selector"`
	// Scope tags, such as `provider`, `model`, or `ml_app`.
	//
	// A request counts toward the budget when it has all of these tags. Keys must be lowercase. Changing them replaces the budget.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_budget#tags AiGatewayBudget#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// UUID of a Datadog Team.
	//
	// When set, only requests attributed to this team count toward the budget. Changing it replaces the budget.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_budget#team_id AiGatewayBudget#team_id}
	TeamId *string `field:"optional" json:"teamId" yaml:"teamId"`
	// UUID of a Datadog user.
	//
	// When set, only this user's requests count toward the budget. Changing it replaces the budget.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_budget#user_id AiGatewayBudget#user_id}
	UserId *string `field:"optional" json:"userId" yaml:"userId"`
	// Fraction of capacity that triggers a warning from the budget's monitor.
	//
	// Must be greater than 0 and at most 1. Defaults to `0.9`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_budget#warning_threshold AiGatewayBudget#warning_threshold}
	WarningThreshold *float64 `field:"optional" json:"warningThreshold" yaml:"warningThreshold"`
}

