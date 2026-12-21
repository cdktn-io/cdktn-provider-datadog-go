// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboardv2

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/dashboardv2/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DashboardV2WidgetHostmapDefinitionRequestOutputReference interface {
	cdktn.ComplexObject
	Child() DashboardV2WidgetHostmapDefinitionRequestChildOutputReference
	ChildInput() *DashboardV2WidgetHostmapDefinitionRequestChild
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
	ConditionalFormats() DashboardV2WidgetHostmapDefinitionRequestConditionalFormatsList
	ConditionalFormatsInput() interface{}
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	Enrichment() DashboardV2WidgetHostmapDefinitionRequestEnrichmentList
	EnrichmentInput() interface{}
	Fill() DashboardV2WidgetHostmapDefinitionRequestFillOutputReference
	FillInput() *DashboardV2WidgetHostmapDefinitionRequestFill
	Filter() *string
	SetFilter(val *string)
	FilterInput() *string
	// Experimental.
	Fqn() *string
	GroupBy() DashboardV2WidgetHostmapDefinitionRequestGroupByList
	GroupByInput() interface{}
	InternalValue() *DashboardV2WidgetHostmapDefinitionRequest
	SetInternalValue(val *DashboardV2WidgetHostmapDefinitionRequest)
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
	Projection() DashboardV2WidgetHostmapDefinitionRequestProjectionOutputReference
	ProjectionInput() *DashboardV2WidgetHostmapDefinitionRequestProjection
	Query() DashboardV2WidgetHostmapDefinitionRequestQueryOutputReference
	QueryInput() *DashboardV2WidgetHostmapDefinitionRequestQuery
	RequestType() *string
	SetRequestType(val *string)
	RequestTypeInput() *string
	Size() DashboardV2WidgetHostmapDefinitionRequestFillOutputReference
	SizeInput() *DashboardV2WidgetHostmapDefinitionRequestSize
	Style() DashboardV2WidgetHostmapDefinitionRequestStyleOutputReference
	StyleInput() *DashboardV2WidgetHostmapDefinitionRequestStyle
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
	PutChild(value *DashboardV2WidgetHostmapDefinitionRequestChild)
	PutConditionalFormats(value interface{})
	PutEnrichment(value interface{})
	PutFill(value *DashboardV2WidgetHostmapDefinitionRequestFill)
	PutGroupBy(value interface{})
	PutProjection(value *DashboardV2WidgetHostmapDefinitionRequestProjection)
	PutQuery(value *DashboardV2WidgetHostmapDefinitionRequestQuery)
	PutSize(value *DashboardV2WidgetHostmapDefinitionRequestSize)
	PutStyle(value *DashboardV2WidgetHostmapDefinitionRequestStyle)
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

// The jsii proxy struct for DashboardV2WidgetHostmapDefinitionRequestOutputReference
type jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) Child() DashboardV2WidgetHostmapDefinitionRequestChildOutputReference {
	var returns DashboardV2WidgetHostmapDefinitionRequestChildOutputReference
	_jsii_.Get(
		j,
		"child",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ChildInput() *DashboardV2WidgetHostmapDefinitionRequestChild {
	var returns *DashboardV2WidgetHostmapDefinitionRequestChild
	_jsii_.Get(
		j,
		"childInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ConditionalFormats() DashboardV2WidgetHostmapDefinitionRequestConditionalFormatsList {
	var returns DashboardV2WidgetHostmapDefinitionRequestConditionalFormatsList
	_jsii_.Get(
		j,
		"conditionalFormats",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ConditionalFormatsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"conditionalFormatsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) Enrichment() DashboardV2WidgetHostmapDefinitionRequestEnrichmentList {
	var returns DashboardV2WidgetHostmapDefinitionRequestEnrichmentList
	_jsii_.Get(
		j,
		"enrichment",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) EnrichmentInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"enrichmentInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) Fill() DashboardV2WidgetHostmapDefinitionRequestFillOutputReference {
	var returns DashboardV2WidgetHostmapDefinitionRequestFillOutputReference
	_jsii_.Get(
		j,
		"fill",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) FillInput() *DashboardV2WidgetHostmapDefinitionRequestFill {
	var returns *DashboardV2WidgetHostmapDefinitionRequestFill
	_jsii_.Get(
		j,
		"fillInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) Filter() *string {
	var returns *string
	_jsii_.Get(
		j,
		"filter",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) FilterInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"filterInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) GroupBy() DashboardV2WidgetHostmapDefinitionRequestGroupByList {
	var returns DashboardV2WidgetHostmapDefinitionRequestGroupByList
	_jsii_.Get(
		j,
		"groupBy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) GroupByInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"groupByInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) InternalValue() *DashboardV2WidgetHostmapDefinitionRequest {
	var returns *DashboardV2WidgetHostmapDefinitionRequest
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) Limit() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"limit",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) LimitInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"limitInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) NodeType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nodeType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) NodeTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nodeTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) NoGroupHosts() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"noGroupHosts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) NoGroupHostsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"noGroupHostsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) NoMetricHosts() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"noMetricHosts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) NoMetricHostsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"noMetricHostsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) Projection() DashboardV2WidgetHostmapDefinitionRequestProjectionOutputReference {
	var returns DashboardV2WidgetHostmapDefinitionRequestProjectionOutputReference
	_jsii_.Get(
		j,
		"projection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ProjectionInput() *DashboardV2WidgetHostmapDefinitionRequestProjection {
	var returns *DashboardV2WidgetHostmapDefinitionRequestProjection
	_jsii_.Get(
		j,
		"projectionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) Query() DashboardV2WidgetHostmapDefinitionRequestQueryOutputReference {
	var returns DashboardV2WidgetHostmapDefinitionRequestQueryOutputReference
	_jsii_.Get(
		j,
		"query",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) QueryInput() *DashboardV2WidgetHostmapDefinitionRequestQuery {
	var returns *DashboardV2WidgetHostmapDefinitionRequestQuery
	_jsii_.Get(
		j,
		"queryInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) RequestType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"requestType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) RequestTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"requestTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) Size() DashboardV2WidgetHostmapDefinitionRequestFillOutputReference {
	var returns DashboardV2WidgetHostmapDefinitionRequestFillOutputReference
	_jsii_.Get(
		j,
		"size",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) SizeInput() *DashboardV2WidgetHostmapDefinitionRequestSize {
	var returns *DashboardV2WidgetHostmapDefinitionRequestSize
	_jsii_.Get(
		j,
		"sizeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) Style() DashboardV2WidgetHostmapDefinitionRequestStyleOutputReference {
	var returns DashboardV2WidgetHostmapDefinitionRequestStyleOutputReference
	_jsii_.Get(
		j,
		"style",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) StyleInput() *DashboardV2WidgetHostmapDefinitionRequestStyle {
	var returns *DashboardV2WidgetHostmapDefinitionRequestStyle
	_jsii_.Get(
		j,
		"styleInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewDashboardV2WidgetHostmapDefinitionRequestOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) DashboardV2WidgetHostmapDefinitionRequestOutputReference {
	_init_.Initialize()

	if err := validateNewDashboardV2WidgetHostmapDefinitionRequestOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.dashboardV2.DashboardV2WidgetHostmapDefinitionRequestOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewDashboardV2WidgetHostmapDefinitionRequestOutputReference_Override(d DashboardV2WidgetHostmapDefinitionRequestOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.dashboardV2.DashboardV2WidgetHostmapDefinitionRequestOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		d,
	)
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference)SetFilter(val *string) {
	if err := j.validateSetFilterParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"filter",
		val,
	)
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference)SetInternalValue(val *DashboardV2WidgetHostmapDefinitionRequest) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference)SetLimit(val *float64) {
	if err := j.validateSetLimitParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"limit",
		val,
	)
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference)SetNodeType(val *string) {
	if err := j.validateSetNodeTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"nodeType",
		val,
	)
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference)SetNoGroupHosts(val interface{}) {
	if err := j.validateSetNoGroupHostsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"noGroupHosts",
		val,
	)
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference)SetNoMetricHosts(val interface{}) {
	if err := j.validateSetNoMetricHostsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"noMetricHosts",
		val,
	)
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference)SetRequestType(val *string) {
	if err := j.validateSetRequestTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"requestType",
		val,
	)
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) PutChild(value *DashboardV2WidgetHostmapDefinitionRequestChild) {
	if err := d.validatePutChildParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putChild",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) PutConditionalFormats(value interface{}) {
	if err := d.validatePutConditionalFormatsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putConditionalFormats",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) PutEnrichment(value interface{}) {
	if err := d.validatePutEnrichmentParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putEnrichment",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) PutFill(value *DashboardV2WidgetHostmapDefinitionRequestFill) {
	if err := d.validatePutFillParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putFill",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) PutGroupBy(value interface{}) {
	if err := d.validatePutGroupByParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putGroupBy",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) PutProjection(value *DashboardV2WidgetHostmapDefinitionRequestProjection) {
	if err := d.validatePutProjectionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putProjection",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) PutQuery(value *DashboardV2WidgetHostmapDefinitionRequestQuery) {
	if err := d.validatePutQueryParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putQuery",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) PutSize(value *DashboardV2WidgetHostmapDefinitionRequestSize) {
	if err := d.validatePutSizeParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putSize",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) PutStyle(value *DashboardV2WidgetHostmapDefinitionRequestStyle) {
	if err := d.validatePutStyleParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putStyle",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ResetChild() {
	_jsii_.InvokeVoid(
		d,
		"resetChild",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ResetConditionalFormats() {
	_jsii_.InvokeVoid(
		d,
		"resetConditionalFormats",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ResetEnrichment() {
	_jsii_.InvokeVoid(
		d,
		"resetEnrichment",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ResetFill() {
	_jsii_.InvokeVoid(
		d,
		"resetFill",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ResetFilter() {
	_jsii_.InvokeVoid(
		d,
		"resetFilter",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ResetGroupBy() {
	_jsii_.InvokeVoid(
		d,
		"resetGroupBy",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ResetLimit() {
	_jsii_.InvokeVoid(
		d,
		"resetLimit",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ResetNodeType() {
	_jsii_.InvokeVoid(
		d,
		"resetNodeType",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ResetNoGroupHosts() {
	_jsii_.InvokeVoid(
		d,
		"resetNoGroupHosts",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ResetNoMetricHosts() {
	_jsii_.InvokeVoid(
		d,
		"resetNoMetricHosts",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ResetProjection() {
	_jsii_.InvokeVoid(
		d,
		"resetProjection",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ResetQuery() {
	_jsii_.InvokeVoid(
		d,
		"resetQuery",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ResetRequestType() {
	_jsii_.InvokeVoid(
		d,
		"resetRequestType",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ResetSize() {
	_jsii_.InvokeVoid(
		d,
		"resetSize",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ResetStyle() {
	_jsii_.InvokeVoid(
		d,
		"resetStyle",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (d *jsiiProxy_DashboardV2WidgetHostmapDefinitionRequestOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

