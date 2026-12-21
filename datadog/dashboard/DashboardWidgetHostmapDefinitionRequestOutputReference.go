// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/dashboard/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DashboardWidgetHostmapDefinitionRequestOutputReference interface {
	cdktn.ComplexObject
	Child() DashboardWidgetHostmapDefinitionRequestChildOutputReference
	ChildInput() *DashboardWidgetHostmapDefinitionRequestChild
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
	ConditionalFormats() DashboardWidgetHostmapDefinitionRequestConditionalFormatsList
	ConditionalFormatsInput() interface{}
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	Enrichment() DashboardWidgetHostmapDefinitionRequestEnrichmentList
	EnrichmentInput() interface{}
	Fill() DashboardWidgetHostmapDefinitionRequestFillOutputReference
	FillInput() *DashboardWidgetHostmapDefinitionRequestFill
	Filter() *string
	SetFilter(val *string)
	FilterInput() *string
	// Experimental.
	Fqn() *string
	GroupBy() DashboardWidgetHostmapDefinitionRequestGroupByList
	GroupByInput() interface{}
	InternalValue() *DashboardWidgetHostmapDefinitionRequest
	SetInternalValue(val *DashboardWidgetHostmapDefinitionRequest)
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
	Projection() DashboardWidgetHostmapDefinitionRequestProjectionOutputReference
	ProjectionInput() *DashboardWidgetHostmapDefinitionRequestProjection
	Query() DashboardWidgetHostmapDefinitionRequestQueryOutputReference
	QueryInput() *DashboardWidgetHostmapDefinitionRequestQuery
	RequestType() *string
	SetRequestType(val *string)
	RequestTypeInput() *string
	Size() DashboardWidgetHostmapDefinitionRequestFillOutputReference
	SizeInput() *DashboardWidgetHostmapDefinitionRequestSize
	Style() DashboardWidgetHostmapDefinitionRequestStyleOutputReference
	StyleInput() *DashboardWidgetHostmapDefinitionRequestStyle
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
	PutChild(value *DashboardWidgetHostmapDefinitionRequestChild)
	PutConditionalFormats(value interface{})
	PutEnrichment(value interface{})
	PutFill(value *DashboardWidgetHostmapDefinitionRequestFill)
	PutGroupBy(value interface{})
	PutProjection(value *DashboardWidgetHostmapDefinitionRequestProjection)
	PutQuery(value *DashboardWidgetHostmapDefinitionRequestQuery)
	PutSize(value *DashboardWidgetHostmapDefinitionRequestSize)
	PutStyle(value *DashboardWidgetHostmapDefinitionRequestStyle)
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

// The jsii proxy struct for DashboardWidgetHostmapDefinitionRequestOutputReference
type jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) Child() DashboardWidgetHostmapDefinitionRequestChildOutputReference {
	var returns DashboardWidgetHostmapDefinitionRequestChildOutputReference
	_jsii_.Get(
		j,
		"child",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ChildInput() *DashboardWidgetHostmapDefinitionRequestChild {
	var returns *DashboardWidgetHostmapDefinitionRequestChild
	_jsii_.Get(
		j,
		"childInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ConditionalFormats() DashboardWidgetHostmapDefinitionRequestConditionalFormatsList {
	var returns DashboardWidgetHostmapDefinitionRequestConditionalFormatsList
	_jsii_.Get(
		j,
		"conditionalFormats",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ConditionalFormatsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"conditionalFormatsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) Enrichment() DashboardWidgetHostmapDefinitionRequestEnrichmentList {
	var returns DashboardWidgetHostmapDefinitionRequestEnrichmentList
	_jsii_.Get(
		j,
		"enrichment",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) EnrichmentInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"enrichmentInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) Fill() DashboardWidgetHostmapDefinitionRequestFillOutputReference {
	var returns DashboardWidgetHostmapDefinitionRequestFillOutputReference
	_jsii_.Get(
		j,
		"fill",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) FillInput() *DashboardWidgetHostmapDefinitionRequestFill {
	var returns *DashboardWidgetHostmapDefinitionRequestFill
	_jsii_.Get(
		j,
		"fillInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) Filter() *string {
	var returns *string
	_jsii_.Get(
		j,
		"filter",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) FilterInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"filterInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) GroupBy() DashboardWidgetHostmapDefinitionRequestGroupByList {
	var returns DashboardWidgetHostmapDefinitionRequestGroupByList
	_jsii_.Get(
		j,
		"groupBy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) GroupByInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"groupByInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) InternalValue() *DashboardWidgetHostmapDefinitionRequest {
	var returns *DashboardWidgetHostmapDefinitionRequest
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) Limit() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"limit",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) LimitInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"limitInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) NodeType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nodeType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) NodeTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nodeTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) NoGroupHosts() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"noGroupHosts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) NoGroupHostsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"noGroupHostsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) NoMetricHosts() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"noMetricHosts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) NoMetricHostsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"noMetricHostsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) Projection() DashboardWidgetHostmapDefinitionRequestProjectionOutputReference {
	var returns DashboardWidgetHostmapDefinitionRequestProjectionOutputReference
	_jsii_.Get(
		j,
		"projection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ProjectionInput() *DashboardWidgetHostmapDefinitionRequestProjection {
	var returns *DashboardWidgetHostmapDefinitionRequestProjection
	_jsii_.Get(
		j,
		"projectionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) Query() DashboardWidgetHostmapDefinitionRequestQueryOutputReference {
	var returns DashboardWidgetHostmapDefinitionRequestQueryOutputReference
	_jsii_.Get(
		j,
		"query",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) QueryInput() *DashboardWidgetHostmapDefinitionRequestQuery {
	var returns *DashboardWidgetHostmapDefinitionRequestQuery
	_jsii_.Get(
		j,
		"queryInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) RequestType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"requestType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) RequestTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"requestTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) Size() DashboardWidgetHostmapDefinitionRequestFillOutputReference {
	var returns DashboardWidgetHostmapDefinitionRequestFillOutputReference
	_jsii_.Get(
		j,
		"size",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) SizeInput() *DashboardWidgetHostmapDefinitionRequestSize {
	var returns *DashboardWidgetHostmapDefinitionRequestSize
	_jsii_.Get(
		j,
		"sizeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) Style() DashboardWidgetHostmapDefinitionRequestStyleOutputReference {
	var returns DashboardWidgetHostmapDefinitionRequestStyleOutputReference
	_jsii_.Get(
		j,
		"style",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) StyleInput() *DashboardWidgetHostmapDefinitionRequestStyle {
	var returns *DashboardWidgetHostmapDefinitionRequestStyle
	_jsii_.Get(
		j,
		"styleInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewDashboardWidgetHostmapDefinitionRequestOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) DashboardWidgetHostmapDefinitionRequestOutputReference {
	_init_.Initialize()

	if err := validateNewDashboardWidgetHostmapDefinitionRequestOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.dashboard.DashboardWidgetHostmapDefinitionRequestOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewDashboardWidgetHostmapDefinitionRequestOutputReference_Override(d DashboardWidgetHostmapDefinitionRequestOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.dashboard.DashboardWidgetHostmapDefinitionRequestOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		d,
	)
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference)SetFilter(val *string) {
	if err := j.validateSetFilterParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"filter",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference)SetInternalValue(val *DashboardWidgetHostmapDefinitionRequest) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference)SetLimit(val *float64) {
	if err := j.validateSetLimitParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"limit",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference)SetNodeType(val *string) {
	if err := j.validateSetNodeTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"nodeType",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference)SetNoGroupHosts(val interface{}) {
	if err := j.validateSetNoGroupHostsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"noGroupHosts",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference)SetNoMetricHosts(val interface{}) {
	if err := j.validateSetNoMetricHostsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"noMetricHosts",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference)SetRequestType(val *string) {
	if err := j.validateSetRequestTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"requestType",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := d.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		d,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := d.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := d.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		d,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := d.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		d,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := d.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		d,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := d.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		d,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := d.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		d,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := d.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		d,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := d.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		d,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := d.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) PutChild(value *DashboardWidgetHostmapDefinitionRequestChild) {
	if err := d.validatePutChildParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putChild",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) PutConditionalFormats(value interface{}) {
	if err := d.validatePutConditionalFormatsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putConditionalFormats",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) PutEnrichment(value interface{}) {
	if err := d.validatePutEnrichmentParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putEnrichment",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) PutFill(value *DashboardWidgetHostmapDefinitionRequestFill) {
	if err := d.validatePutFillParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putFill",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) PutGroupBy(value interface{}) {
	if err := d.validatePutGroupByParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putGroupBy",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) PutProjection(value *DashboardWidgetHostmapDefinitionRequestProjection) {
	if err := d.validatePutProjectionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putProjection",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) PutQuery(value *DashboardWidgetHostmapDefinitionRequestQuery) {
	if err := d.validatePutQueryParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putQuery",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) PutSize(value *DashboardWidgetHostmapDefinitionRequestSize) {
	if err := d.validatePutSizeParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putSize",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) PutStyle(value *DashboardWidgetHostmapDefinitionRequestStyle) {
	if err := d.validatePutStyleParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putStyle",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ResetChild() {
	_jsii_.InvokeVoid(
		d,
		"resetChild",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ResetConditionalFormats() {
	_jsii_.InvokeVoid(
		d,
		"resetConditionalFormats",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ResetEnrichment() {
	_jsii_.InvokeVoid(
		d,
		"resetEnrichment",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ResetFill() {
	_jsii_.InvokeVoid(
		d,
		"resetFill",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ResetFilter() {
	_jsii_.InvokeVoid(
		d,
		"resetFilter",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ResetGroupBy() {
	_jsii_.InvokeVoid(
		d,
		"resetGroupBy",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ResetLimit() {
	_jsii_.InvokeVoid(
		d,
		"resetLimit",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ResetNodeType() {
	_jsii_.InvokeVoid(
		d,
		"resetNodeType",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ResetNoGroupHosts() {
	_jsii_.InvokeVoid(
		d,
		"resetNoGroupHosts",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ResetNoMetricHosts() {
	_jsii_.InvokeVoid(
		d,
		"resetNoMetricHosts",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ResetProjection() {
	_jsii_.InvokeVoid(
		d,
		"resetProjection",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ResetQuery() {
	_jsii_.InvokeVoid(
		d,
		"resetQuery",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ResetRequestType() {
	_jsii_.InvokeVoid(
		d,
		"resetRequestType",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ResetSize() {
	_jsii_.InvokeVoid(
		d,
		"resetSize",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ResetStyle() {
	_jsii_.InvokeVoid(
		d,
		"resetStyle",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := d.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		d,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetHostmapDefinitionRequestOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

