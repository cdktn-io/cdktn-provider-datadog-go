// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationdatabricksaccount

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/integrationdatabricksaccount/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationDatabricksAccountDataflowsOutputReference interface {
	cdktn.ComplexObject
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
	DatabricksCloudCostMetrics() IntegrationDatabricksAccountDataflowsDatabricksCloudCostMetricsOutputReference
	DatabricksCloudCostMetricsInput() interface{}
	DatabricksDataObservabilityJobsMonitoring() IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringOutputReference
	DatabricksDataObservabilityJobsMonitoringInput() interface{}
	DatabricksDataObservabilityQualityMonitoring() IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityQualityMonitoringOutputReference
	DatabricksDataObservabilityQualityMonitoringInput() interface{}
	DatabricksModelServingMetrics() IntegrationDatabricksAccountDataflowsDatabricksModelServingMetricsOutputReference
	DatabricksModelServingMetricsInput() interface{}
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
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
	PutDatabricksCloudCostMetrics(value *IntegrationDatabricksAccountDataflowsDatabricksCloudCostMetrics)
	PutDatabricksDataObservabilityJobsMonitoring(value *IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoring)
	PutDatabricksDataObservabilityQualityMonitoring(value *IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityQualityMonitoring)
	PutDatabricksModelServingMetrics(value *IntegrationDatabricksAccountDataflowsDatabricksModelServingMetrics)
	ResetDatabricksCloudCostMetrics()
	ResetDatabricksDataObservabilityJobsMonitoring()
	ResetDatabricksDataObservabilityQualityMonitoring()
	ResetDatabricksModelServingMetrics()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for IntegrationDatabricksAccountDataflowsOutputReference
type jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) DatabricksCloudCostMetrics() IntegrationDatabricksAccountDataflowsDatabricksCloudCostMetricsOutputReference {
	var returns IntegrationDatabricksAccountDataflowsDatabricksCloudCostMetricsOutputReference
	_jsii_.Get(
		j,
		"databricksCloudCostMetrics",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) DatabricksCloudCostMetricsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"databricksCloudCostMetricsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) DatabricksDataObservabilityJobsMonitoring() IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringOutputReference {
	var returns IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringOutputReference
	_jsii_.Get(
		j,
		"databricksDataObservabilityJobsMonitoring",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) DatabricksDataObservabilityJobsMonitoringInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"databricksDataObservabilityJobsMonitoringInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) DatabricksDataObservabilityQualityMonitoring() IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityQualityMonitoringOutputReference {
	var returns IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityQualityMonitoringOutputReference
	_jsii_.Get(
		j,
		"databricksDataObservabilityQualityMonitoring",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) DatabricksDataObservabilityQualityMonitoringInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"databricksDataObservabilityQualityMonitoringInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) DatabricksModelServingMetrics() IntegrationDatabricksAccountDataflowsDatabricksModelServingMetricsOutputReference {
	var returns IntegrationDatabricksAccountDataflowsDatabricksModelServingMetricsOutputReference
	_jsii_.Get(
		j,
		"databricksModelServingMetrics",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) DatabricksModelServingMetricsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"databricksModelServingMetricsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewIntegrationDatabricksAccountDataflowsOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) IntegrationDatabricksAccountDataflowsOutputReference {
	_init_.Initialize()

	if err := validateNewIntegrationDatabricksAccountDataflowsOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationDatabricksAccount.IntegrationDatabricksAccountDataflowsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewIntegrationDatabricksAccountDataflowsOutputReference_Override(i IntegrationDatabricksAccountDataflowsOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationDatabricksAccount.IntegrationDatabricksAccountDataflowsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		i,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := i.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		i,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := i.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		i,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := i.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		i,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := i.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		i,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := i.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		i,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := i.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		i,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := i.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		i,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := i.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		i,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := i.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		i,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		i,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := i.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		i,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) PutDatabricksCloudCostMetrics(value *IntegrationDatabricksAccountDataflowsDatabricksCloudCostMetrics) {
	if err := i.validatePutDatabricksCloudCostMetricsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putDatabricksCloudCostMetrics",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) PutDatabricksDataObservabilityJobsMonitoring(value *IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoring) {
	if err := i.validatePutDatabricksDataObservabilityJobsMonitoringParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putDatabricksDataObservabilityJobsMonitoring",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) PutDatabricksDataObservabilityQualityMonitoring(value *IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityQualityMonitoring) {
	if err := i.validatePutDatabricksDataObservabilityQualityMonitoringParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putDatabricksDataObservabilityQualityMonitoring",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) PutDatabricksModelServingMetrics(value *IntegrationDatabricksAccountDataflowsDatabricksModelServingMetrics) {
	if err := i.validatePutDatabricksModelServingMetricsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putDatabricksModelServingMetrics",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) ResetDatabricksCloudCostMetrics() {
	_jsii_.InvokeVoid(
		i,
		"resetDatabricksCloudCostMetrics",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) ResetDatabricksDataObservabilityJobsMonitoring() {
	_jsii_.InvokeVoid(
		i,
		"resetDatabricksDataObservabilityJobsMonitoring",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) ResetDatabricksDataObservabilityQualityMonitoring() {
	_jsii_.InvokeVoid(
		i,
		"resetDatabricksDataObservabilityQualityMonitoring",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) ResetDatabricksModelServingMetrics() {
	_jsii_.InvokeVoid(
		i,
		"resetDatabricksModelServingMetrics",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := i.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		i,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

