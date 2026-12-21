// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package oncallteamroutingrules

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/oncallteamroutingrules/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference interface {
	cdktn.ComplexObject
	Channel() *string
	SetChannel(val *string)
	ChannelInput() *string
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
	IncludeDescription() interface{}
	SetIncludeDescription(val interface{})
	IncludeDescriptionInput() interface{}
	IncludeSource() interface{}
	SetIncludeSource(val interface{})
	IncludeSourceInput() interface{}
	InternalValue() interface{}
	SetInternalValue(val interface{})
	MirrorReplies() interface{}
	SetMirrorReplies(val interface{})
	MirrorRepliesInput() interface{}
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
	Workspace() *string
	SetWorkspace(val *string)
	WorkspaceInput() *string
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
	ResetChannel()
	ResetIncludeDescription()
	ResetIncludeSource()
	ResetMirrorReplies()
	ResetWorkspace()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference
type jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) Channel() *string {
	var returns *string
	_jsii_.Get(
		j,
		"channel",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) ChannelInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"channelInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) IncludeDescription() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"includeDescription",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) IncludeDescriptionInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"includeDescriptionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) IncludeSource() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"includeSource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) IncludeSourceInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"includeSourceInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) MirrorReplies() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"mirrorReplies",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) MirrorRepliesInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"mirrorRepliesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) Workspace() *string {
	var returns *string
	_jsii_.Get(
		j,
		"workspace",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) WorkspaceInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"workspaceInput",
		&returns,
	)
	return returns
}


func NewOnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference {
	_init_.Initialize()

	if err := validateNewOnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.onCallTeamRoutingRules.OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewOnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference_Override(o OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.onCallTeamRoutingRules.OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		o,
	)
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference)SetChannel(val *string) {
	if err := j.validateSetChannelParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"channel",
		val,
	)
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference)SetIncludeDescription(val interface{}) {
	if err := j.validateSetIncludeDescriptionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"includeDescription",
		val,
	)
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference)SetIncludeSource(val interface{}) {
	if err := j.validateSetIncludeSourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"includeSource",
		val,
	)
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference)SetMirrorReplies(val interface{}) {
	if err := j.validateSetMirrorRepliesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"mirrorReplies",
		val,
	)
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (j *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference)SetWorkspace(val *string) {
	if err := j.validateSetWorkspaceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"workspace",
		val,
	)
}

func (o *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		o,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (o *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := o.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		o,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (o *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := o.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		o,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (o *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := o.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		o,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (o *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := o.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		o,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (o *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := o.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		o,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (o *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := o.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		o,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (o *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := o.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		o,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (o *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := o.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		o,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (o *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := o.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		o,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (o *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		o,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (o *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := o.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		o,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (o *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) ResetChannel() {
	_jsii_.InvokeVoid(
		o,
		"resetChannel",
		nil, // no parameters
	)
}

func (o *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) ResetIncludeDescription() {
	_jsii_.InvokeVoid(
		o,
		"resetIncludeDescription",
		nil, // no parameters
	)
}

func (o *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) ResetIncludeSource() {
	_jsii_.InvokeVoid(
		o,
		"resetIncludeSource",
		nil, // no parameters
	)
}

func (o *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) ResetMirrorReplies() {
	_jsii_.InvokeVoid(
		o,
		"resetMirrorReplies",
		nil, // no parameters
	)
}

func (o *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) ResetWorkspace() {
	_jsii_.InvokeVoid(
		o,
		"resetWorkspace",
		nil, // no parameters
	)
}

func (o *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := o.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		o,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (o *jsiiProxy_OnCallTeamRoutingRulesRuleActionSendSlackMessageOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		o,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

