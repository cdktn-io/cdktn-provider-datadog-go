// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationdatabricksaccount

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/integrationdatabricksaccount/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference interface {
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
	DdApiKeyId() *string
	SetDdApiKeyId(val *string)
	DdApiKeyIdInput() *string
	DdApiKeySecret() *string
	SetDdApiKeySecret(val *string)
	DdApiKeySecretInput() *string
	// Deprecated: Write-only: the provider never returns this value; reading it always yields null by protocol contract. The getter remains for compatibility and will be removed in a future prebuilt-provider major.
	DdApiKeySecretWo() *string
	// Deprecated: Write-only: the provider never returns this value; reading it always yields null by protocol contract. The getter remains for compatibility and will be removed in a future prebuilt-provider major.
	SetDdApiKeySecretWo(val *string)
	DdApiKeySecretWoInput() *string
	DdApiKeySecretWoVersion() *string
	SetDdApiKeySecretWoVersion(val *string)
	DdApiKeySecretWoVersionInput() *string
	DjmGlobalInitScriptEnabled() interface{}
	SetDjmGlobalInitScriptEnabled(val interface{})
	DjmGlobalInitScriptEnabledInput() interface{}
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	ScriptGpumEnabled() interface{}
	SetScriptGpumEnabled(val interface{})
	ScriptGpumEnabledInput() interface{}
	ScriptLogsEnabled() interface{}
	SetScriptLogsEnabled(val interface{})
	ScriptLogsEnabledInput() interface{}
	ServerlessJobsEnabled() interface{}
	SetServerlessJobsEnabled(val interface{})
	ServerlessJobsEnabledInput() interface{}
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
	ResetDdApiKeyId()
	ResetDdApiKeySecret()
	ResetDdApiKeySecretWo()
	ResetDdApiKeySecretWoVersion()
	ResetDjmGlobalInitScriptEnabled()
	ResetScriptGpumEnabled()
	ResetScriptLogsEnabled()
	ResetServerlessJobsEnabled()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference
type jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) DdApiKeyId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ddApiKeyId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) DdApiKeyIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ddApiKeyIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) DdApiKeySecret() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ddApiKeySecret",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) DdApiKeySecretInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ddApiKeySecretInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) DdApiKeySecretWo() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ddApiKeySecretWo",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) DdApiKeySecretWoInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ddApiKeySecretWoInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) DdApiKeySecretWoVersion() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ddApiKeySecretWoVersion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) DdApiKeySecretWoVersionInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ddApiKeySecretWoVersionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) DjmGlobalInitScriptEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"djmGlobalInitScriptEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) DjmGlobalInitScriptEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"djmGlobalInitScriptEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) ScriptGpumEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"scriptGpumEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) ScriptGpumEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"scriptGpumEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) ScriptLogsEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"scriptLogsEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) ScriptLogsEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"scriptLogsEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) ServerlessJobsEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"serverlessJobsEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) ServerlessJobsEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"serverlessJobsEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewIntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference {
	_init_.Initialize()

	if err := validateNewIntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationDatabricksAccount.IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewIntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference_Override(i IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationDatabricksAccount.IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		i,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference)SetDdApiKeyId(val *string) {
	if err := j.validateSetDdApiKeyIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"ddApiKeyId",
		val,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference)SetDdApiKeySecret(val *string) {
	if err := j.validateSetDdApiKeySecretParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"ddApiKeySecret",
		val,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference)SetDdApiKeySecretWo(val *string) {
	if err := j.validateSetDdApiKeySecretWoParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"ddApiKeySecretWo",
		val,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference)SetDdApiKeySecretWoVersion(val *string) {
	if err := j.validateSetDdApiKeySecretWoVersionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"ddApiKeySecretWoVersion",
		val,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference)SetDjmGlobalInitScriptEnabled(val interface{}) {
	if err := j.validateSetDjmGlobalInitScriptEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"djmGlobalInitScriptEnabled",
		val,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference)SetScriptGpumEnabled(val interface{}) {
	if err := j.validateSetScriptGpumEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"scriptGpumEnabled",
		val,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference)SetScriptLogsEnabled(val interface{}) {
	if err := j.validateSetScriptLogsEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"scriptLogsEnabled",
		val,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference)SetServerlessJobsEnabled(val interface{}) {
	if err := j.validateSetServerlessJobsEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"serverlessJobsEnabled",
		val,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		i,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) ResetDdApiKeyId() {
	_jsii_.InvokeVoid(
		i,
		"resetDdApiKeyId",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) ResetDdApiKeySecret() {
	_jsii_.InvokeVoid(
		i,
		"resetDdApiKeySecret",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) ResetDdApiKeySecretWo() {
	_jsii_.InvokeVoid(
		i,
		"resetDdApiKeySecretWo",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) ResetDdApiKeySecretWoVersion() {
	_jsii_.InvokeVoid(
		i,
		"resetDdApiKeySecretWoVersion",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) ResetDjmGlobalInitScriptEnabled() {
	_jsii_.InvokeVoid(
		i,
		"resetDjmGlobalInitScriptEnabled",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) ResetScriptGpumEnabled() {
	_jsii_.InvokeVoid(
		i,
		"resetScriptGpumEnabled",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) ResetScriptLogsEnabled() {
	_jsii_.InvokeVoid(
		i,
		"resetScriptLogsEnabled",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) ResetServerlessJobsEnabled() {
	_jsii_.InvokeVoid(
		i,
		"resetServerlessJobsEnabled",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (i *jsiiProxy_IntegrationDatabricksAccountDataflowsDatabricksDataObservabilityJobsMonitoringSettingsOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

