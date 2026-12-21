// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationtwilioaccount

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/integrationtwilioaccount/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationTwilioAccountDataflowsOutputReference interface {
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
	TwilioAlertsLogs() IntegrationTwilioAccountDataflowsTwilioAlertsLogsOutputReference
	TwilioAlertsLogsInput() interface{}
	TwilioCallSummariesLogs() IntegrationTwilioAccountDataflowsTwilioAlertsLogsOutputReference
	TwilioCallSummariesLogsInput() interface{}
	TwilioCloudCostMetrics() IntegrationTwilioAccountDataflowsTwilioAlertsLogsOutputReference
	TwilioCloudCostMetricsInput() interface{}
	TwilioEventsLogs() IntegrationTwilioAccountDataflowsTwilioAlertsLogsOutputReference
	TwilioEventsLogsInput() interface{}
	TwilioMessagesLogs() IntegrationTwilioAccountDataflowsTwilioAlertsLogsOutputReference
	TwilioMessagesLogsInput() interface{}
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
	PutTwilioAlertsLogs(value *IntegrationTwilioAccountDataflowsTwilioAlertsLogs)
	PutTwilioCallSummariesLogs(value *IntegrationTwilioAccountDataflowsTwilioCallSummariesLogs)
	PutTwilioCloudCostMetrics(value *IntegrationTwilioAccountDataflowsTwilioCloudCostMetrics)
	PutTwilioEventsLogs(value *IntegrationTwilioAccountDataflowsTwilioEventsLogs)
	PutTwilioMessagesLogs(value *IntegrationTwilioAccountDataflowsTwilioMessagesLogs)
	ResetTwilioAlertsLogs()
	ResetTwilioCallSummariesLogs()
	ResetTwilioCloudCostMetrics()
	ResetTwilioEventsLogs()
	ResetTwilioMessagesLogs()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for IntegrationTwilioAccountDataflowsOutputReference
type jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) TwilioAlertsLogs() IntegrationTwilioAccountDataflowsTwilioAlertsLogsOutputReference {
	var returns IntegrationTwilioAccountDataflowsTwilioAlertsLogsOutputReference
	_jsii_.Get(
		j,
		"twilioAlertsLogs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) TwilioAlertsLogsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"twilioAlertsLogsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) TwilioCallSummariesLogs() IntegrationTwilioAccountDataflowsTwilioAlertsLogsOutputReference {
	var returns IntegrationTwilioAccountDataflowsTwilioAlertsLogsOutputReference
	_jsii_.Get(
		j,
		"twilioCallSummariesLogs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) TwilioCallSummariesLogsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"twilioCallSummariesLogsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) TwilioCloudCostMetrics() IntegrationTwilioAccountDataflowsTwilioAlertsLogsOutputReference {
	var returns IntegrationTwilioAccountDataflowsTwilioAlertsLogsOutputReference
	_jsii_.Get(
		j,
		"twilioCloudCostMetrics",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) TwilioCloudCostMetricsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"twilioCloudCostMetricsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) TwilioEventsLogs() IntegrationTwilioAccountDataflowsTwilioAlertsLogsOutputReference {
	var returns IntegrationTwilioAccountDataflowsTwilioAlertsLogsOutputReference
	_jsii_.Get(
		j,
		"twilioEventsLogs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) TwilioEventsLogsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"twilioEventsLogsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) TwilioMessagesLogs() IntegrationTwilioAccountDataflowsTwilioAlertsLogsOutputReference {
	var returns IntegrationTwilioAccountDataflowsTwilioAlertsLogsOutputReference
	_jsii_.Get(
		j,
		"twilioMessagesLogs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) TwilioMessagesLogsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"twilioMessagesLogsInput",
		&returns,
	)
	return returns
}


func NewIntegrationTwilioAccountDataflowsOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) IntegrationTwilioAccountDataflowsOutputReference {
	_init_.Initialize()

	if err := validateNewIntegrationTwilioAccountDataflowsOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationTwilioAccount.IntegrationTwilioAccountDataflowsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewIntegrationTwilioAccountDataflowsOutputReference_Override(i IntegrationTwilioAccountDataflowsOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationTwilioAccount.IntegrationTwilioAccountDataflowsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		i,
	)
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		i,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) PutTwilioAlertsLogs(value *IntegrationTwilioAccountDataflowsTwilioAlertsLogs) {
	if err := i.validatePutTwilioAlertsLogsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putTwilioAlertsLogs",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) PutTwilioCallSummariesLogs(value *IntegrationTwilioAccountDataflowsTwilioCallSummariesLogs) {
	if err := i.validatePutTwilioCallSummariesLogsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putTwilioCallSummariesLogs",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) PutTwilioCloudCostMetrics(value *IntegrationTwilioAccountDataflowsTwilioCloudCostMetrics) {
	if err := i.validatePutTwilioCloudCostMetricsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putTwilioCloudCostMetrics",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) PutTwilioEventsLogs(value *IntegrationTwilioAccountDataflowsTwilioEventsLogs) {
	if err := i.validatePutTwilioEventsLogsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putTwilioEventsLogs",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) PutTwilioMessagesLogs(value *IntegrationTwilioAccountDataflowsTwilioMessagesLogs) {
	if err := i.validatePutTwilioMessagesLogsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putTwilioMessagesLogs",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) ResetTwilioAlertsLogs() {
	_jsii_.InvokeVoid(
		i,
		"resetTwilioAlertsLogs",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) ResetTwilioCallSummariesLogs() {
	_jsii_.InvokeVoid(
		i,
		"resetTwilioCallSummariesLogs",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) ResetTwilioCloudCostMetrics() {
	_jsii_.InvokeVoid(
		i,
		"resetTwilioCloudCostMetrics",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) ResetTwilioEventsLogs() {
	_jsii_.InvokeVoid(
		i,
		"resetTwilioEventsLogs",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) ResetTwilioMessagesLogs() {
	_jsii_.InvokeVoid(
		i,
		"resetTwilioMessagesLogs",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (i *jsiiProxy_IntegrationTwilioAccountDataflowsOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

