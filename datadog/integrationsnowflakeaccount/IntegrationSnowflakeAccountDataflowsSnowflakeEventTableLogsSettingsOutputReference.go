// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationsnowflakeaccount

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/integrationsnowflakeaccount/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference interface {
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
	EventTableEventsEnabled() interface{}
	SetEventTableEventsEnabled(val interface{})
	EventTableEventsEnabledInput() interface{}
	EventTableLogsEnabled() interface{}
	SetEventTableLogsEnabled(val interface{})
	EventTableLogsEnabledInput() interface{}
	EventTableLogsIntervalMin() *float64
	SetEventTableLogsIntervalMin(val *float64)
	EventTableLogsIntervalMinInput() *float64
	EventTableSpanEventsEnabled() interface{}
	SetEventTableSpanEventsEnabled(val interface{})
	EventTableSpanEventsEnabledInput() interface{}
	EventTableSpansEnabled() interface{}
	SetEventTableSpansEnabled(val interface{})
	EventTableSpansEnabledInput() interface{}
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
	ResetEventTableEventsEnabled()
	ResetEventTableLogsEnabled()
	ResetEventTableLogsIntervalMin()
	ResetEventTableSpanEventsEnabled()
	ResetEventTableSpansEnabled()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference
type jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) EventTableEventsEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"eventTableEventsEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) EventTableEventsEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"eventTableEventsEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) EventTableLogsEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"eventTableLogsEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) EventTableLogsEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"eventTableLogsEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) EventTableLogsIntervalMin() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"eventTableLogsIntervalMin",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) EventTableLogsIntervalMinInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"eventTableLogsIntervalMinInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) EventTableSpanEventsEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"eventTableSpanEventsEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) EventTableSpanEventsEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"eventTableSpanEventsEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) EventTableSpansEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"eventTableSpansEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) EventTableSpansEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"eventTableSpansEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewIntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference {
	_init_.Initialize()

	if err := validateNewIntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationSnowflakeAccount.IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewIntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference_Override(i IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationSnowflakeAccount.IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		i,
	)
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference)SetEventTableEventsEnabled(val interface{}) {
	if err := j.validateSetEventTableEventsEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"eventTableEventsEnabled",
		val,
	)
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference)SetEventTableLogsEnabled(val interface{}) {
	if err := j.validateSetEventTableLogsEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"eventTableLogsEnabled",
		val,
	)
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference)SetEventTableLogsIntervalMin(val *float64) {
	if err := j.validateSetEventTableLogsIntervalMinParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"eventTableLogsIntervalMin",
		val,
	)
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference)SetEventTableSpanEventsEnabled(val interface{}) {
	if err := j.validateSetEventTableSpanEventsEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"eventTableSpanEventsEnabled",
		val,
	)
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference)SetEventTableSpansEnabled(val interface{}) {
	if err := j.validateSetEventTableSpansEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"eventTableSpansEnabled",
		val,
	)
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		i,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) ResetEventTableEventsEnabled() {
	_jsii_.InvokeVoid(
		i,
		"resetEventTableEventsEnabled",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) ResetEventTableLogsEnabled() {
	_jsii_.InvokeVoid(
		i,
		"resetEventTableLogsEnabled",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) ResetEventTableLogsIntervalMin() {
	_jsii_.InvokeVoid(
		i,
		"resetEventTableLogsIntervalMin",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) ResetEventTableSpanEventsEnabled() {
	_jsii_.InvokeVoid(
		i,
		"resetEventTableSpanEventsEnabled",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) ResetEventTableSpansEnabled() {
	_jsii_.InvokeVoid(
		i,
		"resetEventTableSpansEnabled",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsSettingsOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

