// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaicomplianceaccount

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/integrationopenaicomplianceaccount/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationOpenaiComplianceAccountDataflowsOutputReference interface {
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
	OpenaiComplianceAgentConsole() IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference
	OpenaiComplianceAgentConsoleInput() interface{}
	OpenaiComplianceAppAuthLogs() IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference
	OpenaiComplianceAppAuthLogsInput() interface{}
	OpenaiComplianceAppLogs() IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference
	OpenaiComplianceAppLogsInput() interface{}
	OpenaiComplianceAuditLogs() IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference
	OpenaiComplianceAuditLogsInput() interface{}
	OpenaiComplianceAuthLogs() IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference
	OpenaiComplianceAuthLogsInput() interface{}
	OpenaiComplianceCodexLogs() IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference
	OpenaiComplianceCodexLogsInput() interface{}
	OpenaiComplianceCodexSecurityLogs() IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference
	OpenaiComplianceCodexSecurityLogsInput() interface{}
	OpenaiComplianceConversationMessages() IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference
	OpenaiComplianceConversationMessagesInput() interface{}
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
	PutOpenaiComplianceAgentConsole(value *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAgentConsole)
	PutOpenaiComplianceAppAuthLogs(value *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppAuthLogs)
	PutOpenaiComplianceAppLogs(value *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogs)
	PutOpenaiComplianceAuditLogs(value *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAuditLogs)
	PutOpenaiComplianceAuthLogs(value *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAuthLogs)
	PutOpenaiComplianceCodexLogs(value *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceCodexLogs)
	PutOpenaiComplianceCodexSecurityLogs(value *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceCodexSecurityLogs)
	PutOpenaiComplianceConversationMessages(value *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceConversationMessages)
	ResetOpenaiComplianceAgentConsole()
	ResetOpenaiComplianceAppAuthLogs()
	ResetOpenaiComplianceAppLogs()
	ResetOpenaiComplianceAuditLogs()
	ResetOpenaiComplianceAuthLogs()
	ResetOpenaiComplianceCodexLogs()
	ResetOpenaiComplianceCodexSecurityLogs()
	ResetOpenaiComplianceConversationMessages()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for IntegrationOpenaiComplianceAccountDataflowsOutputReference
type jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) OpenaiComplianceAgentConsole() IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference {
	var returns IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference
	_jsii_.Get(
		j,
		"openaiComplianceAgentConsole",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) OpenaiComplianceAgentConsoleInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"openaiComplianceAgentConsoleInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) OpenaiComplianceAppAuthLogs() IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference {
	var returns IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference
	_jsii_.Get(
		j,
		"openaiComplianceAppAuthLogs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) OpenaiComplianceAppAuthLogsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"openaiComplianceAppAuthLogsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) OpenaiComplianceAppLogs() IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference {
	var returns IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference
	_jsii_.Get(
		j,
		"openaiComplianceAppLogs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) OpenaiComplianceAppLogsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"openaiComplianceAppLogsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) OpenaiComplianceAuditLogs() IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference {
	var returns IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference
	_jsii_.Get(
		j,
		"openaiComplianceAuditLogs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) OpenaiComplianceAuditLogsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"openaiComplianceAuditLogsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) OpenaiComplianceAuthLogs() IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference {
	var returns IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference
	_jsii_.Get(
		j,
		"openaiComplianceAuthLogs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) OpenaiComplianceAuthLogsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"openaiComplianceAuthLogsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) OpenaiComplianceCodexLogs() IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference {
	var returns IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference
	_jsii_.Get(
		j,
		"openaiComplianceCodexLogs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) OpenaiComplianceCodexLogsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"openaiComplianceCodexLogsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) OpenaiComplianceCodexSecurityLogs() IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference {
	var returns IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference
	_jsii_.Get(
		j,
		"openaiComplianceCodexSecurityLogs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) OpenaiComplianceCodexSecurityLogsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"openaiComplianceCodexSecurityLogsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) OpenaiComplianceConversationMessages() IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference {
	var returns IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference
	_jsii_.Get(
		j,
		"openaiComplianceConversationMessages",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) OpenaiComplianceConversationMessagesInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"openaiComplianceConversationMessagesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewIntegrationOpenaiComplianceAccountDataflowsOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) IntegrationOpenaiComplianceAccountDataflowsOutputReference {
	_init_.Initialize()

	if err := validateNewIntegrationOpenaiComplianceAccountDataflowsOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflowsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewIntegrationOpenaiComplianceAccountDataflowsOutputReference_Override(i IntegrationOpenaiComplianceAccountDataflowsOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflowsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		i,
	)
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		i,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) PutOpenaiComplianceAgentConsole(value *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAgentConsole) {
	if err := i.validatePutOpenaiComplianceAgentConsoleParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putOpenaiComplianceAgentConsole",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) PutOpenaiComplianceAppAuthLogs(value *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppAuthLogs) {
	if err := i.validatePutOpenaiComplianceAppAuthLogsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putOpenaiComplianceAppAuthLogs",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) PutOpenaiComplianceAppLogs(value *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogs) {
	if err := i.validatePutOpenaiComplianceAppLogsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putOpenaiComplianceAppLogs",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) PutOpenaiComplianceAuditLogs(value *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAuditLogs) {
	if err := i.validatePutOpenaiComplianceAuditLogsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putOpenaiComplianceAuditLogs",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) PutOpenaiComplianceAuthLogs(value *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAuthLogs) {
	if err := i.validatePutOpenaiComplianceAuthLogsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putOpenaiComplianceAuthLogs",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) PutOpenaiComplianceCodexLogs(value *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceCodexLogs) {
	if err := i.validatePutOpenaiComplianceCodexLogsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putOpenaiComplianceCodexLogs",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) PutOpenaiComplianceCodexSecurityLogs(value *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceCodexSecurityLogs) {
	if err := i.validatePutOpenaiComplianceCodexSecurityLogsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putOpenaiComplianceCodexSecurityLogs",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) PutOpenaiComplianceConversationMessages(value *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceConversationMessages) {
	if err := i.validatePutOpenaiComplianceConversationMessagesParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putOpenaiComplianceConversationMessages",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) ResetOpenaiComplianceAgentConsole() {
	_jsii_.InvokeVoid(
		i,
		"resetOpenaiComplianceAgentConsole",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) ResetOpenaiComplianceAppAuthLogs() {
	_jsii_.InvokeVoid(
		i,
		"resetOpenaiComplianceAppAuthLogs",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) ResetOpenaiComplianceAppLogs() {
	_jsii_.InvokeVoid(
		i,
		"resetOpenaiComplianceAppLogs",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) ResetOpenaiComplianceAuditLogs() {
	_jsii_.InvokeVoid(
		i,
		"resetOpenaiComplianceAuditLogs",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) ResetOpenaiComplianceAuthLogs() {
	_jsii_.InvokeVoid(
		i,
		"resetOpenaiComplianceAuthLogs",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) ResetOpenaiComplianceCodexLogs() {
	_jsii_.InvokeVoid(
		i,
		"resetOpenaiComplianceCodexLogs",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) ResetOpenaiComplianceCodexSecurityLogs() {
	_jsii_.InvokeVoid(
		i,
		"resetOpenaiComplianceCodexSecurityLogs",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) ResetOpenaiComplianceConversationMessages() {
	_jsii_.InvokeVoid(
		i,
		"resetOpenaiComplianceConversationMessages",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (i *jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

