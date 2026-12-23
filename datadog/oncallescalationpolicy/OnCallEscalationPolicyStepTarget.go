// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package oncallescalationpolicy


type OnCallEscalationPolicyStepTarget struct {
	// Agent target configuration. This feature is in preview. Contact Datadog Support for access.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/on_call_escalation_policy#agent OnCallEscalationPolicy#agent}
	Agent *OnCallEscalationPolicyStepTargetAgent `field:"optional" json:"agent" yaml:"agent"`
	// For schedule targets, specifies which on-call user to page.
	//
	// Valid values: `current` (default), `previous`, `next`. Valid values are `current`, `previous`, `next`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/on_call_escalation_policy#position OnCallEscalationPolicy#position}
	Position *string `field:"optional" json:"position" yaml:"position"`
	// Targeted schedule ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/on_call_escalation_policy#schedule OnCallEscalationPolicy#schedule}
	Schedule *string `field:"optional" json:"schedule" yaml:"schedule"`
	// Targeted team ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/on_call_escalation_policy#team OnCallEscalationPolicy#team}
	Team *string `field:"optional" json:"team" yaml:"team"`
	// Targeted user ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/on_call_escalation_policy#user OnCallEscalationPolicy#user}
	User *string `field:"optional" json:"user" yaml:"user"`
}

