// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package derivedmetric

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DerivedMetricConfig struct {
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
	// The definition of a derived metric as a formula over one or more queries.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/derived_metric#definition DerivedMetric#definition}
	Definition *DerivedMetricDefinition `field:"required" json:"definition" yaml:"definition"`
	// Caller-assigned name sent as the create ID.
	//
	// After import, the first apply adopts the configured name through an update using the canonical API ID, without replacing the resource. Once the name is stored in state, changing it replaces the resource. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/derived_metric#name DerivedMetric#name}
	Name *string `field:"required" json:"name" yaml:"name"`
}

