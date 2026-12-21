// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/monitor/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference interface {
	cdktn.ComplexObject
	AutoResolveDays() *float64
	SetAutoResolveDays(val *float64)
	AutoResolveDaysInput() *float64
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
	EnableFlatlineDetection() interface{}
	SetEnableFlatlineDetection(val interface{})
	EnableFlatlineDetectionInput() interface{}
	// Experimental.
	Fqn() *string
	Function() *string
	SetFunction(val *string)
	FunctionInput() *string
	InternalValue() *MonitorVariablesDataQualityQueryMonitorOptionsModelConfiguration
	SetInternalValue(val *MonitorVariablesDataQualityQueryMonitorOptionsModelConfiguration)
	MinLowerBoundSize() *float64
	SetMinLowerBoundSize(val *float64)
	MinLowerBoundSizeInput() *float64
	MinUpperBoundSize() *float64
	SetMinUpperBoundSize(val *float64)
	MinUpperBoundSizeInput() *float64
	ModelBoundsOverride() *string
	SetModelBoundsOverride(val *string)
	ModelBoundsOverrideInput() *string
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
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
	ResetAutoResolveDays()
	ResetEnableFlatlineDetection()
	ResetFunction()
	ResetMinLowerBoundSize()
	ResetMinUpperBoundSize()
	ResetModelBoundsOverride()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference
type jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) AutoResolveDays() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"autoResolveDays",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) AutoResolveDaysInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"autoResolveDaysInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) EnableFlatlineDetection() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"enableFlatlineDetection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) EnableFlatlineDetectionInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"enableFlatlineDetectionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) Function() *string {
	var returns *string
	_jsii_.Get(
		j,
		"function",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) FunctionInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"functionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) InternalValue() *MonitorVariablesDataQualityQueryMonitorOptionsModelConfiguration {
	var returns *MonitorVariablesDataQualityQueryMonitorOptionsModelConfiguration
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) MinLowerBoundSize() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"minLowerBoundSize",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) MinLowerBoundSizeInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"minLowerBoundSizeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) MinUpperBoundSize() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"minUpperBoundSize",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) MinUpperBoundSizeInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"minUpperBoundSizeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) ModelBoundsOverride() *string {
	var returns *string
	_jsii_.Get(
		j,
		"modelBoundsOverride",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) ModelBoundsOverrideInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"modelBoundsOverrideInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewMonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference {
	_init_.Initialize()

	if err := validateNewMonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.monitor.MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewMonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference_Override(m MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.monitor.MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		m,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference)SetAutoResolveDays(val *float64) {
	if err := j.validateSetAutoResolveDaysParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"autoResolveDays",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference)SetEnableFlatlineDetection(val interface{}) {
	if err := j.validateSetEnableFlatlineDetectionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"enableFlatlineDetection",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference)SetFunction(val *string) {
	if err := j.validateSetFunctionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"function",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference)SetInternalValue(val *MonitorVariablesDataQualityQueryMonitorOptionsModelConfiguration) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference)SetMinLowerBoundSize(val *float64) {
	if err := j.validateSetMinLowerBoundSizeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"minLowerBoundSize",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference)SetMinUpperBoundSize(val *float64) {
	if err := j.validateSetMinUpperBoundSizeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"minUpperBoundSize",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference)SetModelBoundsOverride(val *string) {
	if err := j.validateSetModelBoundsOverrideParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"modelBoundsOverride",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		m,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := m.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		m,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := m.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		m,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := m.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		m,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := m.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		m,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := m.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		m,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := m.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		m,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := m.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		m,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := m.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		m,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := m.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		m,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		m,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := m.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		m,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) ResetAutoResolveDays() {
	_jsii_.InvokeVoid(
		m,
		"resetAutoResolveDays",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) ResetEnableFlatlineDetection() {
	_jsii_.InvokeVoid(
		m,
		"resetEnableFlatlineDetection",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) ResetFunction() {
	_jsii_.InvokeVoid(
		m,
		"resetFunction",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) ResetMinLowerBoundSize() {
	_jsii_.InvokeVoid(
		m,
		"resetMinLowerBoundSize",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) ResetMinUpperBoundSize() {
	_jsii_.InvokeVoid(
		m,
		"resetMinUpperBoundSize",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) ResetModelBoundsOverride() {
	_jsii_.InvokeVoid(
		m,
		"resetModelBoundsOverride",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := m.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		m,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		m,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

