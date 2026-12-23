// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package tagrule

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type TagRuleConfig struct {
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
	// Human-readable name for the tag rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/tag_rule#name TagRule#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// How the rule is enforced.
	//
	// `surfacing` only highlights non-compliant telemetry, while `blocking` rejects telemetry that violates the rule. The API only accepts `surfacing` at creation time, so creating a rule directly as `blocking` requires `force_blocking_on_create` to be set to `true`. Using `blocking` at all requires blocking tag rules to be enabled for your organization; otherwise the API returns `403 permission denied`. Valid values are `blocking`, `surfacing`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/tag_rule#rule_type TagRule#rule_type}
	RuleType *string `field:"required" json:"ruleType" yaml:"ruleType"`
	// The scope the rule applies within.
	//
	// Typically an environment, team, or organization-level identifier used to limit where the rule is enforced.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/tag_rule#scope TagRule#scope}
	Scope *string `field:"required" json:"scope" yaml:"scope"`
	// The telemetry source that the tag rule applies to.
	//
	// This field cannot be updated after creation; changing it forces a new resource. Valid values are `logs`, `spans`, `metrics`, `rum`, `feed`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/tag_rule#source TagRule#source}
	Source *string `field:"required" json:"source" yaml:"source"`
	// The tag key that the rule governs (for example, `service`).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/tag_rule#tag_key TagRule#tag_key}
	TagKey *string `field:"required" json:"tagKey" yaml:"tagKey"`
	// One or more patterns that valid values for the tag key must match.
	//
	// At least one pattern is required. These are not regular expressions: the API restricts pattern characters to `A-Za-z0-9_:-.,/*`, with `*` acting as a wildcard. A bare `*` accepts any value, so `["*"]` with `required = true` means the tag must be present with any value, and `["*"]` with `negated = true` means the tag must be absent. A bare `*` cannot be combined with `required` and `negated` both `false` (the rule would have no effect) or both `true` (no value could comply).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/tag_rule#tag_value_patterns TagRule#tag_value_patterns}
	TagValuePatterns *[]*string `field:"required" json:"tagValuePatterns" yaml:"tagValuePatterns"`
	// Whether the rule is currently enforced. Defaults to `true`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/tag_rule#enabled TagRule#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// Set to `true` to allow creating a rule with `rule_type` set to `blocking`.
	//
	// The Datadog API only accepts `surfacing` at creation time, so the provider creates the rule as `surfacing` and then immediately updates it to `blocking`, which makes the create non-atomic: if the update fails, a `surfacing` rule is left behind and the resource is marked tainted. This field is only read during creation and is not sent to the API; changing it afterwards produces a diff that has no effect.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/tag_rule#force_blocking_on_create TagRule#force_blocking_on_create}
	ForceBlockingOnCreate interface{} `field:"optional" json:"forceBlockingOnCreate" yaml:"forceBlockingOnCreate"`
	// Whether destroying this resource permanently deletes the tag rule.
	//
	// When set to `false` the rule is soft-deleted instead, which keeps it recoverable and preserves its historical compliance score data. This field is only read during deletion and is not sent to the API on create or update. Defaults to `true`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/tag_rule#hard_delete TagRule#hard_delete}
	HardDelete interface{} `field:"optional" json:"hardDelete" yaml:"hardDelete"`
	// When `true`, the rule matches tag values that do NOT match any of the supplied patterns. Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/tag_rule#negated TagRule#negated}
	Negated interface{} `field:"optional" json:"negated" yaml:"negated"`
	// When `true`, telemetry without this tag is treated as a violation. Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/tag_rule#required TagRule#required}
	Required interface{} `field:"optional" json:"required" yaml:"required"`
}

