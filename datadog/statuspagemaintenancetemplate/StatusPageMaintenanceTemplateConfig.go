// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package statuspagemaintenancetemplate

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type StatusPageMaintenanceTemplateConfig struct {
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
	// The name of the maintenance template.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page_maintenance_template#name StatusPageMaintenanceTemplate#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The ID of the status page this maintenance template belongs to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page_maintenance_template#page_id StatusPageMaintenanceTemplate#page_id}
	PageId *string `field:"required" json:"pageId" yaml:"pageId"`
	// The pre-filled description shown once the maintenance is completed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page_maintenance_template#completed_description StatusPageMaintenanceTemplate#completed_description}
	CompletedDescription *string `field:"optional" json:"completedDescription" yaml:"completedDescription"`
	// The IDs of the components affected by a maintenance created from this template.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page_maintenance_template#component_ids StatusPageMaintenanceTemplate#component_ids}
	ComponentIds *[]*string `field:"optional" json:"componentIds" yaml:"componentIds"`
	// The pre-filled description shown while the maintenance is in progress.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page_maintenance_template#in_progress_description StatusPageMaintenanceTemplate#in_progress_description}
	InProgressDescription *string `field:"optional" json:"inProgressDescription" yaml:"inProgressDescription"`
	// The title used for a maintenance created from this template.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page_maintenance_template#maintenance_title StatusPageMaintenanceTemplate#maintenance_title}
	MaintenanceTitle *string `field:"optional" json:"maintenanceTitle" yaml:"maintenanceTitle"`
	// The pre-filled description shown while the maintenance is scheduled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page_maintenance_template#scheduled_description StatusPageMaintenanceTemplate#scheduled_description}
	ScheduledDescription *string `field:"optional" json:"scheduledDescription" yaml:"scheduledDescription"`
}

