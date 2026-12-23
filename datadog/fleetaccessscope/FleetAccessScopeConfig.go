// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package fleetaccessscope

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type FleetAccessScopeConfig struct {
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
	// Human-readable name of the access scope.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/fleet_access_scope#description FleetAccessScope#description}
	Description *string `field:"required" json:"description" yaml:"description"`
	// Deployment types governed by the access scope. At least one of `upgrade` or `configure` must be `true`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/fleet_access_scope#features FleetAccessScope#features}
	Features *FleetAccessScopeFeatures `field:"required" json:"features" yaml:"features"`
	// Fleet query defining which Agents belong to the scope. An empty string matches every Agent. Defaults to `""`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/fleet_access_scope#query FleetAccessScope#query}
	Query *string `field:"optional" json:"query" yaml:"query"`
}

