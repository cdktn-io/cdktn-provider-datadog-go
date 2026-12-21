// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package powerpackv2

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/powerpackv2/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type PowerpackV2WidgetHostmapDefinitionRequestOutputReference interface {
	cdktn.ComplexObject
	Child() PowerpackV2WidgetHostmapDefinitionRequestChildOutputReference
	ChildInput() *PowerpackV2WidgetHostmapDefinitionRequestChild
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
	ConditionalFormats() PowerpackV2WidgetHostmapDefinitionRequestConditionalFormatsList
	ConditionalFormatsInput() interface{}
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	Enrichment() PowerpackV2WidgetHostmapDefinitionRequestEnrichmentList
	EnrichmentInput() interface{}
	Fill() PowerpackV2WidgetHostmapDefinitionRequestFillOutputReference
	FillInput() *PowerpackV2WidgetHostmapDefinitionRequestFill
	Filter() *string
	SetFilter(val *string)
	FilterInput() *string
	// Experimental.
	Fqn() *string
	GroupBy() PowerpackV2WidgetHostmapDefinitionRequestGroupByList
	GroupByInput() interface{}
	InternalValue() *PowerpackV2WidgetHostmapDefinitionRequest
	SetInternalValue(val *PowerpackV2WidgetHostmapDefinitionRequest)
	Limit() *float64
	SetLimit(val *float64)
	LimitInput() *float64
	NodeType() *string
	SetNodeType(val *string)
	NodeTypeInput() *string
	NoGroupHosts() interface{}
	SetNoGroupHosts(val interface{})
	NoGroupHostsInput() interface{}
	NoMetricHosts() interface{}
	SetNoMetricHosts(val interface{})
	NoMetricHostsInput() interface{}
	Projection() PowerpackV2WidgetHostmapDefinitionRequestProjectionOutputReference
	ProjectionInput() *PowerpackV2WidgetHostmapDefinitionRequestProjection
	Query() PowerpackV2WidgetHostmapDefinitionRequestQueryOutputReference
	QueryInput() *PowerpackV2WidgetHostmapDefinitionRequestQuery
	RequestType() *string
	SetRequestType(val *string)
	RequestTypeInput() *string
	Size() PowerpackV2WidgetHostmapDefinitionRequestFillOutputReference
	SizeInput() *PowerpackV2WidgetHostmapDefinitionRequestSize
	Style() PowerpackV2WidgetHostmapDefinitionRequestStyleOutputReference
	StyleInput() *PowerpackV2WidgetHostmapDefinitionRequestStyle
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
	PutChild(value *PowerpackV2WidgetHostmapDefinitionRequestChild)
	PutConditionalFormats(value interface{})
	PutEnrichment(value interface{})
	PutFill(value *PowerpackV2WidgetHostmapDefinitionRequestFill)
	PutGroupBy(value interface{})
	PutProjection(value *PowerpackV2WidgetHostmapDefinitionRequestProjection)
	PutQuery(value *PowerpackV2WidgetHostmapDefinitionRequestQuery)
	PutSize(value *PowerpackV2WidgetHostmapDefinitionRequestSize)
	PutStyle(value *PowerpackV2WidgetHostmapDefinitionRequestStyle)
	ResetChild()
	ResetConditionalFormats()
	ResetEnrichment()
	ResetFill()
	ResetFilter()
	ResetGroupBy()
	ResetLimit()
	ResetNodeType()
	ResetNoGroupHosts()
	ResetNoMetricHosts()
	ResetProjection()
	ResetQuery()
	ResetRequestType()
	ResetSize()
	ResetStyle()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for PowerpackV2WidgetHostmapDefinitionRequestOutputReference
type jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) Child() PowerpackV2WidgetHostmapDefinitionRequestChildOutputReference {
	var returns PowerpackV2WidgetHostmapDefinitionRequestChildOutputReference
	_jsii_.Get(
		j,
		"child",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ChildInput() *PowerpackV2WidgetHostmapDefinitionRequestChild {
	var returns *PowerpackV2WidgetHostmapDefinitionRequestChild
	_jsii_.Get(
		j,
		"childInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ConditionalFormats() PowerpackV2WidgetHostmapDefinitionRequestConditionalFormatsList {
	var returns PowerpackV2WidgetHostmapDefinitionRequestConditionalFormatsList
	_jsii_.Get(
		j,
		"conditionalFormats",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ConditionalFormatsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"conditionalFormatsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) Enrichment() PowerpackV2WidgetHostmapDefinitionRequestEnrichmentList {
	var returns PowerpackV2WidgetHostmapDefinitionRequestEnrichmentList
	_jsii_.Get(
		j,
		"enrichment",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) EnrichmentInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"enrichmentInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) Fill() PowerpackV2WidgetHostmapDefinitionRequestFillOutputReference {
	var returns PowerpackV2WidgetHostmapDefinitionRequestFillOutputReference
	_jsii_.Get(
		j,
		"fill",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) FillInput() *PowerpackV2WidgetHostmapDefinitionRequestFill {
	var returns *PowerpackV2WidgetHostmapDefinitionRequestFill
	_jsii_.Get(
		j,
		"fillInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) Filter() *string {
	var returns *string
	_jsii_.Get(
		j,
		"filter",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) FilterInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"filterInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) GroupBy() PowerpackV2WidgetHostmapDefinitionRequestGroupByList {
	var returns PowerpackV2WidgetHostmapDefinitionRequestGroupByList
	_jsii_.Get(
		j,
		"groupBy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) GroupByInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"groupByInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) InternalValue() *PowerpackV2WidgetHostmapDefinitionRequest {
	var returns *PowerpackV2WidgetHostmapDefinitionRequest
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) Limit() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"limit",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) LimitInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"limitInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) NodeType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nodeType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) NodeTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nodeTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) NoGroupHosts() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"noGroupHosts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) NoGroupHostsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"noGroupHostsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) NoMetricHosts() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"noMetricHosts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) NoMetricHostsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"noMetricHostsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) Projection() PowerpackV2WidgetHostmapDefinitionRequestProjectionOutputReference {
	var returns PowerpackV2WidgetHostmapDefinitionRequestProjectionOutputReference
	_jsii_.Get(
		j,
		"projection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ProjectionInput() *PowerpackV2WidgetHostmapDefinitionRequestProjection {
	var returns *PowerpackV2WidgetHostmapDefinitionRequestProjection
	_jsii_.Get(
		j,
		"projectionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) Query() PowerpackV2WidgetHostmapDefinitionRequestQueryOutputReference {
	var returns PowerpackV2WidgetHostmapDefinitionRequestQueryOutputReference
	_jsii_.Get(
		j,
		"query",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) QueryInput() *PowerpackV2WidgetHostmapDefinitionRequestQuery {
	var returns *PowerpackV2WidgetHostmapDefinitionRequestQuery
	_jsii_.Get(
		j,
		"queryInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) RequestType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"requestType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) RequestTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"requestTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) Size() PowerpackV2WidgetHostmapDefinitionRequestFillOutputReference {
	var returns PowerpackV2WidgetHostmapDefinitionRequestFillOutputReference
	_jsii_.Get(
		j,
		"size",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) SizeInput() *PowerpackV2WidgetHostmapDefinitionRequestSize {
	var returns *PowerpackV2WidgetHostmapDefinitionRequestSize
	_jsii_.Get(
		j,
		"sizeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) Style() PowerpackV2WidgetHostmapDefinitionRequestStyleOutputReference {
	var returns PowerpackV2WidgetHostmapDefinitionRequestStyleOutputReference
	_jsii_.Get(
		j,
		"style",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) StyleInput() *PowerpackV2WidgetHostmapDefinitionRequestStyle {
	var returns *PowerpackV2WidgetHostmapDefinitionRequestStyle
	_jsii_.Get(
		j,
		"styleInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewPowerpackV2WidgetHostmapDefinitionRequestOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) PowerpackV2WidgetHostmapDefinitionRequestOutputReference {
	_init_.Initialize()

	if err := validateNewPowerpackV2WidgetHostmapDefinitionRequestOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.powerpackV2.PowerpackV2WidgetHostmapDefinitionRequestOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewPowerpackV2WidgetHostmapDefinitionRequestOutputReference_Override(p PowerpackV2WidgetHostmapDefinitionRequestOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.powerpackV2.PowerpackV2WidgetHostmapDefinitionRequestOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		p,
	)
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference)SetFilter(val *string) {
	if err := j.validateSetFilterParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"filter",
		val,
	)
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference)SetInternalValue(val *PowerpackV2WidgetHostmapDefinitionRequest) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference)SetLimit(val *float64) {
	if err := j.validateSetLimitParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"limit",
		val,
	)
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference)SetNodeType(val *string) {
	if err := j.validateSetNodeTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"nodeType",
		val,
	)
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference)SetNoGroupHosts(val interface{}) {
	if err := j.validateSetNoGroupHostsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"noGroupHosts",
		val,
	)
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference)SetNoMetricHosts(val interface{}) {
	if err := j.validateSetNoMetricHostsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"noMetricHosts",
		val,
	)
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference)SetRequestType(val *string) {
	if err := j.validateSetRequestTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"requestType",
		val,
	)
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		p,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := p.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		p,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := p.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		p,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := p.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		p,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := p.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		p,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := p.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		p,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := p.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		p,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := p.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		p,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := p.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		p,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := p.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		p,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		p,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := p.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		p,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) PutChild(value *PowerpackV2WidgetHostmapDefinitionRequestChild) {
	if err := p.validatePutChildParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"putChild",
		[]interface{}{value},
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) PutConditionalFormats(value interface{}) {
	if err := p.validatePutConditionalFormatsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"putConditionalFormats",
		[]interface{}{value},
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) PutEnrichment(value interface{}) {
	if err := p.validatePutEnrichmentParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"putEnrichment",
		[]interface{}{value},
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) PutFill(value *PowerpackV2WidgetHostmapDefinitionRequestFill) {
	if err := p.validatePutFillParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"putFill",
		[]interface{}{value},
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) PutGroupBy(value interface{}) {
	if err := p.validatePutGroupByParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"putGroupBy",
		[]interface{}{value},
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) PutProjection(value *PowerpackV2WidgetHostmapDefinitionRequestProjection) {
	if err := p.validatePutProjectionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"putProjection",
		[]interface{}{value},
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) PutQuery(value *PowerpackV2WidgetHostmapDefinitionRequestQuery) {
	if err := p.validatePutQueryParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"putQuery",
		[]interface{}{value},
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) PutSize(value *PowerpackV2WidgetHostmapDefinitionRequestSize) {
	if err := p.validatePutSizeParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"putSize",
		[]interface{}{value},
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) PutStyle(value *PowerpackV2WidgetHostmapDefinitionRequestStyle) {
	if err := p.validatePutStyleParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"putStyle",
		[]interface{}{value},
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ResetChild() {
	_jsii_.InvokeVoid(
		p,
		"resetChild",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ResetConditionalFormats() {
	_jsii_.InvokeVoid(
		p,
		"resetConditionalFormats",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ResetEnrichment() {
	_jsii_.InvokeVoid(
		p,
		"resetEnrichment",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ResetFill() {
	_jsii_.InvokeVoid(
		p,
		"resetFill",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ResetFilter() {
	_jsii_.InvokeVoid(
		p,
		"resetFilter",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ResetGroupBy() {
	_jsii_.InvokeVoid(
		p,
		"resetGroupBy",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ResetLimit() {
	_jsii_.InvokeVoid(
		p,
		"resetLimit",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ResetNodeType() {
	_jsii_.InvokeVoid(
		p,
		"resetNodeType",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ResetNoGroupHosts() {
	_jsii_.InvokeVoid(
		p,
		"resetNoGroupHosts",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ResetNoMetricHosts() {
	_jsii_.InvokeVoid(
		p,
		"resetNoMetricHosts",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ResetProjection() {
	_jsii_.InvokeVoid(
		p,
		"resetProjection",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ResetQuery() {
	_jsii_.InvokeVoid(
		p,
		"resetQuery",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ResetRequestType() {
	_jsii_.InvokeVoid(
		p,
		"resetRequestType",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ResetSize() {
	_jsii_.InvokeVoid(
		p,
		"resetSize",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ResetStyle() {
	_jsii_.InvokeVoid(
		p,
		"resetStyle",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := p.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		p,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PowerpackV2WidgetHostmapDefinitionRequestOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		p,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

