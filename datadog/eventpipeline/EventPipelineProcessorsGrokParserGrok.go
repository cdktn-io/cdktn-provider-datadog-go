// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package eventpipeline


type EventPipelineProcessorsGrokParserGrok struct {
	// Match rules for the grok parser, separated by a new line.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#match_rules EventPipeline#match_rules}
	MatchRules *string `field:"required" json:"matchRules" yaml:"matchRules"`
	// Support rules for the grok parser, separated by a new line. Defaults to `""`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#support_rules EventPipeline#support_rules}
	SupportRules *string `field:"optional" json:"supportRules" yaml:"supportRules"`
}

