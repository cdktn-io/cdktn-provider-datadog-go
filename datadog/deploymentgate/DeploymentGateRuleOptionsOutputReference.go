// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package deploymentgate

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/deploymentgate/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DeploymentGateRuleOptionsOutputReference interface {
	cdktn.ComplexObject
	AllowedResources() *[]*string
	SetAllowedResources(val *[]*string)
	AllowedResourcesInput() *[]*string
	// the index of the complex object in a list.
	// Experimental.
	ComplexObjectIndex() interface{}
	// Experimental.
	SetComplexObjectIndex(val interface{})
	// set to true if this item is from inside a set and needs tolist() for accessing it set to "0" for single list items.
	// Experimental.
	ComplexObjectIsFromSet() *bool
	// Experimental.
	SetComplexObjectIsFromSet(val *bool)
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	Duration() *float64
	SetDuration(val *float64)
	DurationInput() *float64
	ExcludedResources() *[]*string
	SetExcludedResources(val *[]*string)
	ExcludedResourcesInput() *[]*string
	FailOnNoData() interface{}
	SetFailOnNoData(val interface{})
	FailOnNoDataInput() interface{}
	FailOnNoGroupsFound() interface{}
	SetFailOnNoGroupsFound(val interface{})
	FailOnNoGroupsFoundInput() interface{}
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	MonitorIds() DeploymentGateRuleOptionsMonitorIdsList
	MonitorIdsInput() interface{}
	Query() *string
	SetQuery(val *string)
	QueryInput() *string
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
	Warmup() *float64
	SetWarmup(val *float64)
	WarmupInput() *float64
	// Experimental.
	ComputeFqn() *string
	// Experimental.
	GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{}
	// Experimental.
	GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable
	// Experimental.
	GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool
	// Experimental.
	GetListAttribute(terraformAttribute *string) *[]*string
	// Experimental.
	GetNumberAttribute(terraformAttribute *string) *float64
	// Experimental.
	GetNumberListAttribute(terraformAttribute *string) *[]*float64
	// Experimental.
	GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64
	// Experimental.
	GetStringAttribute(terraformAttribute *string) *string
	// Experimental.
	GetStringMapAttribute(terraformAttribute *string) *map[string]*string
	// Experimental.
	InterpolationAsList() cdktn.IResolvable
	// Experimental.
	InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable
	PutMonitorIds(value interface{})
	ResetAllowedResources()
	ResetDuration()
	ResetExcludedResources()
	ResetFailOnNoData()
	ResetFailOnNoGroupsFound()
	ResetMonitorIds()
	ResetQuery()
	ResetWarmup()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for DeploymentGateRuleOptionsOutputReference
type jsiiProxy_DeploymentGateRuleOptionsOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) AllowedResources() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"allowedResources",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) AllowedResourcesInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"allowedResourcesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) Duration() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"duration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) DurationInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"durationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) ExcludedResources() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"excludedResources",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) ExcludedResourcesInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"excludedResourcesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) FailOnNoData() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"failOnNoData",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) FailOnNoDataInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"failOnNoDataInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) FailOnNoGroupsFound() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"failOnNoGroupsFound",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) FailOnNoGroupsFoundInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"failOnNoGroupsFoundInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) MonitorIds() DeploymentGateRuleOptionsMonitorIdsList {
	var returns DeploymentGateRuleOptionsMonitorIdsList
	_jsii_.Get(
		j,
		"monitorIds",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) MonitorIdsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"monitorIdsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) Query() *string {
	var returns *string
	_jsii_.Get(
		j,
		"query",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) QueryInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"queryInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) Warmup() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"warmup",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference) WarmupInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"warmupInput",
		&returns,
	)
	return returns
}


func NewDeploymentGateRuleOptionsOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) DeploymentGateRuleOptionsOutputReference {
	_init_.Initialize()

	if err := validateNewDeploymentGateRuleOptionsOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_DeploymentGateRuleOptionsOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.deploymentGate.DeploymentGateRuleOptionsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewDeploymentGateRuleOptionsOutputReference_Override(d DeploymentGateRuleOptionsOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.deploymentGate.DeploymentGateRuleOptionsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		d,
	)
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference)SetAllowedResources(val *[]*string) {
	if err := j.validateSetAllowedResourcesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"allowedResources",
		val,
	)
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference)SetDuration(val *float64) {
	if err := j.validateSetDurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"duration",
		val,
	)
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference)SetExcludedResources(val *[]*string) {
	if err := j.validateSetExcludedResourcesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"excludedResources",
		val,
	)
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference)SetFailOnNoData(val interface{}) {
	if err := j.validateSetFailOnNoDataParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"failOnNoData",
		val,
	)
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference)SetFailOnNoGroupsFound(val interface{}) {
	if err := j.validateSetFailOnNoGroupsFoundParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"failOnNoGroupsFound",
		val,
	)
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference)SetQuery(val *string) {
	if err := j.validateSetQueryParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"query",
		val,
	)
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (j *jsiiProxy_DeploymentGateRuleOptionsOutputReference)SetWarmup(val *float64) {
	if err := j.validateSetWarmupParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"warmup",
		val,
	)
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := d.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		d,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := d.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := d.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		d,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := d.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		d,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := d.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		d,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := d.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		d,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := d.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		d,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := d.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		d,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := d.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		d,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := d.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) PutMonitorIds(value interface{}) {
	if err := d.validatePutMonitorIdsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putMonitorIds",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) ResetAllowedResources() {
	_jsii_.InvokeVoid(
		d,
		"resetAllowedResources",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) ResetDuration() {
	_jsii_.InvokeVoid(
		d,
		"resetDuration",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) ResetExcludedResources() {
	_jsii_.InvokeVoid(
		d,
		"resetExcludedResources",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) ResetFailOnNoData() {
	_jsii_.InvokeVoid(
		d,
		"resetFailOnNoData",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) ResetFailOnNoGroupsFound() {
	_jsii_.InvokeVoid(
		d,
		"resetFailOnNoGroupsFound",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) ResetMonitorIds() {
	_jsii_.InvokeVoid(
		d,
		"resetMonitorIds",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) ResetQuery() {
	_jsii_.InvokeVoid(
		d,
		"resetQuery",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) ResetWarmup() {
	_jsii_.InvokeVoid(
		d,
		"resetWarmup",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := d.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		d,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DeploymentGateRuleOptionsOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

