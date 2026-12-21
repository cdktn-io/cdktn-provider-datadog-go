// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package rumretentionquota

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/rumretentionquota/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type RumRetentionQuotaCustomOutputReference interface {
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
	DailyResetTime() *string
	SetDailyResetTime(val *string)
	DailyResetTimeInput() *string
	DailyResetTimezone() *string
	SetDailyResetTimezone(val *string)
	DailyResetTimezoneInput() *string
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	QuotaReachedAction() *string
	SetQuotaReachedAction(val *string)
	QuotaReachedActionInput() *string
	SessionLimit() *float64
	SetSessionLimit(val *float64)
	SessionLimitInput() *float64
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
	WindowType() *string
	SetWindowType(val *string)
	WindowTypeInput() *string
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
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for RumRetentionQuotaCustomOutputReference
type jsiiProxy_RumRetentionQuotaCustomOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference) DailyResetTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"dailyResetTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference) DailyResetTimeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"dailyResetTimeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference) DailyResetTimezone() *string {
	var returns *string
	_jsii_.Get(
		j,
		"dailyResetTimezone",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference) DailyResetTimezoneInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"dailyResetTimezoneInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference) QuotaReachedAction() *string {
	var returns *string
	_jsii_.Get(
		j,
		"quotaReachedAction",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference) QuotaReachedActionInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"quotaReachedActionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference) SessionLimit() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"sessionLimit",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference) SessionLimitInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"sessionLimitInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference) WindowType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"windowType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference) WindowTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"windowTypeInput",
		&returns,
	)
	return returns
}


func NewRumRetentionQuotaCustomOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) RumRetentionQuotaCustomOutputReference {
	_init_.Initialize()

	if err := validateNewRumRetentionQuotaCustomOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_RumRetentionQuotaCustomOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.rumRetentionQuota.RumRetentionQuotaCustomOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewRumRetentionQuotaCustomOutputReference_Override(r RumRetentionQuotaCustomOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.rumRetentionQuota.RumRetentionQuotaCustomOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		r,
	)
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference)SetDailyResetTime(val *string) {
	if err := j.validateSetDailyResetTimeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"dailyResetTime",
		val,
	)
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference)SetDailyResetTimezone(val *string) {
	if err := j.validateSetDailyResetTimezoneParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"dailyResetTimezone",
		val,
	)
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference)SetQuotaReachedAction(val *string) {
	if err := j.validateSetQuotaReachedActionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"quotaReachedAction",
		val,
	)
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference)SetSessionLimit(val *float64) {
	if err := j.validateSetSessionLimitParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"sessionLimit",
		val,
	)
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (j *jsiiProxy_RumRetentionQuotaCustomOutputReference)SetWindowType(val *string) {
	if err := j.validateSetWindowTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"windowType",
		val,
	)
}

func (r *jsiiProxy_RumRetentionQuotaCustomOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		r,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (r *jsiiProxy_RumRetentionQuotaCustomOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := r.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		r,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (r *jsiiProxy_RumRetentionQuotaCustomOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := r.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		r,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (r *jsiiProxy_RumRetentionQuotaCustomOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := r.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		r,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (r *jsiiProxy_RumRetentionQuotaCustomOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := r.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		r,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (r *jsiiProxy_RumRetentionQuotaCustomOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := r.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		r,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (r *jsiiProxy_RumRetentionQuotaCustomOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := r.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		r,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (r *jsiiProxy_RumRetentionQuotaCustomOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := r.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		r,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (r *jsiiProxy_RumRetentionQuotaCustomOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := r.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		r,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (r *jsiiProxy_RumRetentionQuotaCustomOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := r.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		r,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (r *jsiiProxy_RumRetentionQuotaCustomOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		r,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (r *jsiiProxy_RumRetentionQuotaCustomOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := r.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		r,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (r *jsiiProxy_RumRetentionQuotaCustomOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := r.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		r,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (r *jsiiProxy_RumRetentionQuotaCustomOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		r,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

