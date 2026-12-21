// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/dashboard/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DashboardWidgetWildcardDefinitionRequestOutputReference interface {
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
	HistogramRequest() DashboardWidgetWildcardDefinitionRequestHistogramRequestOutputReference
	HistogramRequestInput() *DashboardWidgetWildcardDefinitionRequestHistogramRequest
	InternalValue() interface{}
	SetInternalValue(val interface{})
	ListstreamRequest() DashboardWidgetWildcardDefinitionRequestListstreamRequestOutputReference
	ListstreamRequestInput() *DashboardWidgetWildcardDefinitionRequestListstreamRequest
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
	TimeseriesRequest() DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference
	TimeseriesRequestInput() *DashboardWidgetWildcardDefinitionRequestTimeseriesRequest
	TreemapRequest() DashboardWidgetWildcardDefinitionRequestTreemapRequestOutputReference
	TreemapRequestInput() *DashboardWidgetWildcardDefinitionRequestTreemapRequest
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
	PutHistogramRequest(value *DashboardWidgetWildcardDefinitionRequestHistogramRequest)
	PutListstreamRequest(value *DashboardWidgetWildcardDefinitionRequestListstreamRequest)
	PutTimeseriesRequest(value *DashboardWidgetWildcardDefinitionRequestTimeseriesRequest)
	PutTreemapRequest(value *DashboardWidgetWildcardDefinitionRequestTreemapRequest)
	ResetHistogramRequest()
	ResetListstreamRequest()
	ResetTimeseriesRequest()
	ResetTreemapRequest()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for DashboardWidgetWildcardDefinitionRequestOutputReference
type jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) HistogramRequest() DashboardWidgetWildcardDefinitionRequestHistogramRequestOutputReference {
	var returns DashboardWidgetWildcardDefinitionRequestHistogramRequestOutputReference
	_jsii_.Get(
		j,
		"histogramRequest",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) HistogramRequestInput() *DashboardWidgetWildcardDefinitionRequestHistogramRequest {
	var returns *DashboardWidgetWildcardDefinitionRequestHistogramRequest
	_jsii_.Get(
		j,
		"histogramRequestInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) ListstreamRequest() DashboardWidgetWildcardDefinitionRequestListstreamRequestOutputReference {
	var returns DashboardWidgetWildcardDefinitionRequestListstreamRequestOutputReference
	_jsii_.Get(
		j,
		"liststreamRequest",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) ListstreamRequestInput() *DashboardWidgetWildcardDefinitionRequestListstreamRequest {
	var returns *DashboardWidgetWildcardDefinitionRequestListstreamRequest
	_jsii_.Get(
		j,
		"liststreamRequestInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) TimeseriesRequest() DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference {
	var returns DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference
	_jsii_.Get(
		j,
		"timeseriesRequest",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) TimeseriesRequestInput() *DashboardWidgetWildcardDefinitionRequestTimeseriesRequest {
	var returns *DashboardWidgetWildcardDefinitionRequestTimeseriesRequest
	_jsii_.Get(
		j,
		"timeseriesRequestInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) TreemapRequest() DashboardWidgetWildcardDefinitionRequestTreemapRequestOutputReference {
	var returns DashboardWidgetWildcardDefinitionRequestTreemapRequestOutputReference
	_jsii_.Get(
		j,
		"treemapRequest",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) TreemapRequestInput() *DashboardWidgetWildcardDefinitionRequestTreemapRequest {
	var returns *DashboardWidgetWildcardDefinitionRequestTreemapRequest
	_jsii_.Get(
		j,
		"treemapRequestInput",
		&returns,
	)
	return returns
}


func NewDashboardWidgetWildcardDefinitionRequestOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) DashboardWidgetWildcardDefinitionRequestOutputReference {
	_init_.Initialize()

	if err := validateNewDashboardWidgetWildcardDefinitionRequestOutputReferenceParameters(terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet); err != nil {
		panic(err)
	}
	j := jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.dashboard.DashboardWidgetWildcardDefinitionRequestOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		&j,
	)

	return &j
}

func NewDashboardWidgetWildcardDefinitionRequestOutputReference_Override(d DashboardWidgetWildcardDefinitionRequestOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.dashboard.DashboardWidgetWildcardDefinitionRequestOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		d,
	)
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) PutHistogramRequest(value *DashboardWidgetWildcardDefinitionRequestHistogramRequest) {
	if err := d.validatePutHistogramRequestParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putHistogramRequest",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) PutListstreamRequest(value *DashboardWidgetWildcardDefinitionRequestListstreamRequest) {
	if err := d.validatePutListstreamRequestParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putListstreamRequest",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) PutTimeseriesRequest(value *DashboardWidgetWildcardDefinitionRequestTimeseriesRequest) {
	if err := d.validatePutTimeseriesRequestParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putTimeseriesRequest",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) PutTreemapRequest(value *DashboardWidgetWildcardDefinitionRequestTreemapRequest) {
	if err := d.validatePutTreemapRequestParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putTreemapRequest",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) ResetHistogramRequest() {
	_jsii_.InvokeVoid(
		d,
		"resetHistogramRequest",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) ResetListstreamRequest() {
	_jsii_.InvokeVoid(
		d,
		"resetListstreamRequest",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) ResetTimeseriesRequest() {
	_jsii_.InvokeVoid(
		d,
		"resetTimeseriesRequest",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) ResetTreemapRequest() {
	_jsii_.InvokeVoid(
		d,
		"resetTreemapRequest",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

