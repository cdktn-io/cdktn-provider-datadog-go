// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package aigatewaypolicy


type AiGatewayPolicyTiers struct {
	// Targets in the tier.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_policy#targets AiGatewayPolicy#targets}
	Targets interface{} `field:"required" json:"targets" yaml:"targets"`
}

