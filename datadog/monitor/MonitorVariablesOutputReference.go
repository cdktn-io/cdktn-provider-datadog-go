// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/monitor/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type MonitorVariablesOutputReference interface {
	cdktn.ComplexObject
	AggregateAugmentedQuery() MonitorVariablesAggregateAugmentedQueryList
	AggregateAugmentedQueryInput() interface{}
	AggregateFilteredQuery() MonitorVariablesAggregateFilteredQueryList
	AggregateFilteredQueryInput() interface{}
	CloudCostQuery() MonitorVariablesCloudCostQueryList
	CloudCostQueryInput() interface{}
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
	DataJobsQuery() MonitorVariablesDataJobsQueryList
	DataJobsQueryInput() interface{}
	DataQualityQuery() MonitorVariablesDataQualityQueryList
	DataQualityQueryInput() interface{}
	EventQuery() MonitorVariablesEventQueryList
	EventQueryInput() interface{}
	// Experimental.
	Fqn() *string
	InternalValue() *MonitorVariables
	SetInternalValue(val *MonitorVariables)
	MetricQuery() MonitorVariablesMetricQueryList
	MetricQueryInput() interface{}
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
	PutAggregateAugmentedQuery(value interface{})
	PutAggregateFilteredQuery(value interface{})
	PutCloudCostQuery(value interface{})
	PutDataJobsQuery(value interface{})
	PutDataQualityQuery(value interface{})
	PutEventQuery(value interface{})
	PutMetricQuery(value interface{})
	ResetAggregateAugmentedQuery()
	ResetAggregateFilteredQuery()
	ResetCloudCostQuery()
	ResetDataJobsQuery()
	ResetDataQualityQuery()
	ResetEventQuery()
	ResetMetricQuery()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for MonitorVariablesOutputReference
type jsiiProxy_MonitorVariablesOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_MonitorVariablesOutputReference) AggregateAugmentedQuery() MonitorVariablesAggregateAugmentedQueryList {
	var returns MonitorVariablesAggregateAugmentedQueryList
	_jsii_.Get(
		j,
		"aggregateAugmentedQuery",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesOutputReference) AggregateAugmentedQueryInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"aggregateAugmentedQueryInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesOutputReference) AggregateFilteredQuery() MonitorVariablesAggregateFilteredQueryList {
	var returns MonitorVariablesAggregateFilteredQueryList
	_jsii_.Get(
		j,
		"aggregateFilteredQuery",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesOutputReference) AggregateFilteredQueryInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"aggregateFilteredQueryInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesOutputReference) CloudCostQuery() MonitorVariablesCloudCostQueryList {
	var returns MonitorVariablesCloudCostQueryList
	_jsii_.Get(
		j,
		"cloudCostQuery",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesOutputReference) CloudCostQueryInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"cloudCostQueryInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesOutputReference) DataJobsQuery() MonitorVariablesDataJobsQueryList {
	var returns MonitorVariablesDataJobsQueryList
	_jsii_.Get(
		j,
		"dataJobsQuery",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesOutputReference) DataJobsQueryInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"dataJobsQueryInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesOutputReference) DataQualityQuery() MonitorVariablesDataQualityQueryList {
	var returns MonitorVariablesDataQualityQueryList
	_jsii_.Get(
		j,
		"dataQualityQuery",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesOutputReference) DataQualityQueryInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"dataQualityQueryInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesOutputReference) EventQuery() MonitorVariablesEventQueryList {
	var returns MonitorVariablesEventQueryList
	_jsii_.Get(
		j,
		"eventQuery",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesOutputReference) EventQueryInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"eventQueryInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesOutputReference) InternalValue() *MonitorVariables {
	var returns *MonitorVariables
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesOutputReference) MetricQuery() MonitorVariablesMetricQueryList {
	var returns MonitorVariablesMetricQueryList
	_jsii_.Get(
		j,
		"metricQuery",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesOutputReference) MetricQueryInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"metricQueryInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewMonitorVariablesOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) MonitorVariablesOutputReference {
	_init_.Initialize()

	if err := validateNewMonitorVariablesOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_MonitorVariablesOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.monitor.MonitorVariablesOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewMonitorVariablesOutputReference_Override(m MonitorVariablesOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.monitor.MonitorVariablesOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		m,
	)
}

func (j *jsiiProxy_MonitorVariablesOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesOutputReference)SetInternalValue(val *MonitorVariables) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (m *jsiiProxy_MonitorVariablesOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		m,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (m *jsiiProxy_MonitorVariablesOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (m *jsiiProxy_MonitorVariablesOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (m *jsiiProxy_MonitorVariablesOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (m *jsiiProxy_MonitorVariablesOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (m *jsiiProxy_MonitorVariablesOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (m *jsiiProxy_MonitorVariablesOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (m *jsiiProxy_MonitorVariablesOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (m *jsiiProxy_MonitorVariablesOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (m *jsiiProxy_MonitorVariablesOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		m,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (m *jsiiProxy_MonitorVariablesOutputReference) PutAggregateAugmentedQuery(value interface{}) {
	if err := m.validatePutAggregateAugmentedQueryParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putAggregateAugmentedQuery",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MonitorVariablesOutputReference) PutAggregateFilteredQuery(value interface{}) {
	if err := m.validatePutAggregateFilteredQueryParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putAggregateFilteredQuery",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MonitorVariablesOutputReference) PutCloudCostQuery(value interface{}) {
	if err := m.validatePutCloudCostQueryParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putCloudCostQuery",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MonitorVariablesOutputReference) PutDataJobsQuery(value interface{}) {
	if err := m.validatePutDataJobsQueryParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putDataJobsQuery",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MonitorVariablesOutputReference) PutDataQualityQuery(value interface{}) {
	if err := m.validatePutDataQualityQueryParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putDataQualityQuery",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MonitorVariablesOutputReference) PutEventQuery(value interface{}) {
	if err := m.validatePutEventQueryParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putEventQuery",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MonitorVariablesOutputReference) PutMetricQuery(value interface{}) {
	if err := m.validatePutMetricQueryParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putMetricQuery",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MonitorVariablesOutputReference) ResetAggregateAugmentedQuery() {
	_jsii_.InvokeVoid(
		m,
		"resetAggregateAugmentedQuery",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesOutputReference) ResetAggregateFilteredQuery() {
	_jsii_.InvokeVoid(
		m,
		"resetAggregateFilteredQuery",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesOutputReference) ResetCloudCostQuery() {
	_jsii_.InvokeVoid(
		m,
		"resetCloudCostQuery",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesOutputReference) ResetDataJobsQuery() {
	_jsii_.InvokeVoid(
		m,
		"resetDataJobsQuery",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesOutputReference) ResetDataQualityQuery() {
	_jsii_.InvokeVoid(
		m,
		"resetDataQualityQuery",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesOutputReference) ResetEventQuery() {
	_jsii_.InvokeVoid(
		m,
		"resetEventQuery",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesOutputReference) ResetMetricQuery() {
	_jsii_.InvokeVoid(
		m,
		"resetMetricQuery",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (m *jsiiProxy_MonitorVariablesOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		m,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

