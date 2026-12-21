// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionconnection

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/actionconnection/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ActionConnectionDatadogApiKeyOutputReference interface {
	cdktn.ComplexObject
	ApiKey() *string
	SetApiKey(val *string)
	ApiKeyAwsSecretsManager() ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference
	ApiKeyAwsSecretsManagerInput() interface{}
	ApiKeyInput() *string
	AppKey() *string
	SetAppKey(val *string)
	AppKeyAwsSecretsManager() ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference
	AppKeyAwsSecretsManagerInput() interface{}
	AppKeyInput() *string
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
	Datacenter() *string
	SetDatacenter(val *string)
	DatacenterAwsSecretsManager() ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference
	DatacenterAwsSecretsManagerInput() interface{}
	DatacenterInput() *string
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	Subdomain() *string
	SetSubdomain(val *string)
	SubdomainAwsSecretsManager() ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference
	SubdomainAwsSecretsManagerInput() interface{}
	SubdomainInput() *string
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
	PutApiKeyAwsSecretsManager(value *ActionConnectionDatadogApiKeyApiKeyAwsSecretsManager)
	PutAppKeyAwsSecretsManager(value *ActionConnectionDatadogApiKeyAppKeyAwsSecretsManager)
	PutDatacenterAwsSecretsManager(value *ActionConnectionDatadogApiKeyDatacenterAwsSecretsManager)
	PutSubdomainAwsSecretsManager(value *ActionConnectionDatadogApiKeySubdomainAwsSecretsManager)
	ResetApiKey()
	ResetApiKeyAwsSecretsManager()
	ResetAppKey()
	ResetAppKeyAwsSecretsManager()
	ResetDatacenter()
	ResetDatacenterAwsSecretsManager()
	ResetSubdomain()
	ResetSubdomainAwsSecretsManager()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for ActionConnectionDatadogApiKeyOutputReference
type jsiiProxy_ActionConnectionDatadogApiKeyOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) ApiKey() *string {
	var returns *string
	_jsii_.Get(
		j,
		"apiKey",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) ApiKeyAwsSecretsManager() ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference {
	var returns ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference
	_jsii_.Get(
		j,
		"apiKeyAwsSecretsManager",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) ApiKeyAwsSecretsManagerInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"apiKeyAwsSecretsManagerInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) ApiKeyInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"apiKeyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) AppKey() *string {
	var returns *string
	_jsii_.Get(
		j,
		"appKey",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) AppKeyAwsSecretsManager() ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference {
	var returns ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference
	_jsii_.Get(
		j,
		"appKeyAwsSecretsManager",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) AppKeyAwsSecretsManagerInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"appKeyAwsSecretsManagerInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) AppKeyInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"appKeyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) Datacenter() *string {
	var returns *string
	_jsii_.Get(
		j,
		"datacenter",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) DatacenterAwsSecretsManager() ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference {
	var returns ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference
	_jsii_.Get(
		j,
		"datacenterAwsSecretsManager",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) DatacenterAwsSecretsManagerInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"datacenterAwsSecretsManagerInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) DatacenterInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"datacenterInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) Subdomain() *string {
	var returns *string
	_jsii_.Get(
		j,
		"subdomain",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) SubdomainAwsSecretsManager() ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference {
	var returns ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference
	_jsii_.Get(
		j,
		"subdomainAwsSecretsManager",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) SubdomainAwsSecretsManagerInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"subdomainAwsSecretsManagerInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) SubdomainInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"subdomainInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewActionConnectionDatadogApiKeyOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) ActionConnectionDatadogApiKeyOutputReference {
	_init_.Initialize()

	if err := validateNewActionConnectionDatadogApiKeyOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_ActionConnectionDatadogApiKeyOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.actionConnection.ActionConnectionDatadogApiKeyOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewActionConnectionDatadogApiKeyOutputReference_Override(a ActionConnectionDatadogApiKeyOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.actionConnection.ActionConnectionDatadogApiKeyOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		a,
	)
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference)SetApiKey(val *string) {
	if err := j.validateSetApiKeyParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"apiKey",
		val,
	)
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference)SetAppKey(val *string) {
	if err := j.validateSetAppKeyParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"appKey",
		val,
	)
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference)SetDatacenter(val *string) {
	if err := j.validateSetDatacenterParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"datacenter",
		val,
	)
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference)SetSubdomain(val *string) {
	if err := j.validateSetSubdomainParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"subdomain",
		val,
	)
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := a.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		a,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := a.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		a,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := a.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		a,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := a.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		a,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := a.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		a,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := a.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		a,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := a.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		a,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := a.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		a,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := a.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		a,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		a,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := a.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		a,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) PutApiKeyAwsSecretsManager(value *ActionConnectionDatadogApiKeyApiKeyAwsSecretsManager) {
	if err := a.validatePutApiKeyAwsSecretsManagerParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putApiKeyAwsSecretsManager",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) PutAppKeyAwsSecretsManager(value *ActionConnectionDatadogApiKeyAppKeyAwsSecretsManager) {
	if err := a.validatePutAppKeyAwsSecretsManagerParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putAppKeyAwsSecretsManager",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) PutDatacenterAwsSecretsManager(value *ActionConnectionDatadogApiKeyDatacenterAwsSecretsManager) {
	if err := a.validatePutDatacenterAwsSecretsManagerParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putDatacenterAwsSecretsManager",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) PutSubdomainAwsSecretsManager(value *ActionConnectionDatadogApiKeySubdomainAwsSecretsManager) {
	if err := a.validatePutSubdomainAwsSecretsManagerParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putSubdomainAwsSecretsManager",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) ResetApiKey() {
	_jsii_.InvokeVoid(
		a,
		"resetApiKey",
		nil, // no parameters
	)
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) ResetApiKeyAwsSecretsManager() {
	_jsii_.InvokeVoid(
		a,
		"resetApiKeyAwsSecretsManager",
		nil, // no parameters
	)
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) ResetAppKey() {
	_jsii_.InvokeVoid(
		a,
		"resetAppKey",
		nil, // no parameters
	)
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) ResetAppKeyAwsSecretsManager() {
	_jsii_.InvokeVoid(
		a,
		"resetAppKeyAwsSecretsManager",
		nil, // no parameters
	)
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) ResetDatacenter() {
	_jsii_.InvokeVoid(
		a,
		"resetDatacenter",
		nil, // no parameters
	)
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) ResetDatacenterAwsSecretsManager() {
	_jsii_.InvokeVoid(
		a,
		"resetDatacenterAwsSecretsManager",
		nil, // no parameters
	)
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) ResetSubdomain() {
	_jsii_.InvokeVoid(
		a,
		"resetSubdomain",
		nil, // no parameters
	)
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) ResetSubdomainAwsSecretsManager() {
	_jsii_.InvokeVoid(
		a,
		"resetSubdomainAwsSecretsManager",
		nil, // no parameters
	)
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := a.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		a,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ActionConnectionDatadogApiKeyOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

