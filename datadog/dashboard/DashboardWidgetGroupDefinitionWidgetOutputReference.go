// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/dashboard/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DashboardWidgetGroupDefinitionWidgetOutputReference interface {
	cdktn.ComplexObject
	AlertGraphDefinition() DashboardWidgetAlertGraphDefinitionOutputReference
	AlertGraphDefinitionInput() *DashboardWidgetGroupDefinitionWidgetAlertGraphDefinition
	AlertValueDefinition() DashboardWidgetAlertValueDefinitionOutputReference
	AlertValueDefinitionInput() *DashboardWidgetGroupDefinitionWidgetAlertValueDefinition
	BarChartDefinition() DashboardWidgetBarChartDefinitionOutputReference
	BarChartDefinitionInput() *DashboardWidgetGroupDefinitionWidgetBarChartDefinition
	ChangeDefinition() DashboardWidgetChangeDefinitionOutputReference
	ChangeDefinitionInput() *DashboardWidgetGroupDefinitionWidgetChangeDefinition
	CheckStatusDefinition() DashboardWidgetCheckStatusDefinitionOutputReference
	CheckStatusDefinitionInput() *DashboardWidgetGroupDefinitionWidgetCheckStatusDefinition
	CohortDefinition() DashboardWidgetCohortDefinitionOutputReference
	CohortDefinitionInput() *DashboardWidgetGroupDefinitionWidgetCohortDefinition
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
	DistributionDefinition() DashboardWidgetDistributionDefinitionOutputReference
	DistributionDefinitionInput() *DashboardWidgetGroupDefinitionWidgetDistributionDefinition
	EmbeddedAppDefinition() DashboardWidgetEmbeddedAppDefinitionOutputReference
	EmbeddedAppDefinitionInput() *DashboardWidgetGroupDefinitionWidgetEmbeddedAppDefinition
	EventStreamDefinition() DashboardWidgetEventStreamDefinitionOutputReference
	EventStreamDefinitionInput() *DashboardWidgetGroupDefinitionWidgetEventStreamDefinition
	EventTimelineDefinition() DashboardWidgetEventTimelineDefinitionOutputReference
	EventTimelineDefinitionInput() *DashboardWidgetGroupDefinitionWidgetEventTimelineDefinition
	// Experimental.
	Fqn() *string
	FreeTextDefinition() DashboardWidgetFreeTextDefinitionOutputReference
	FreeTextDefinitionInput() *DashboardWidgetGroupDefinitionWidgetFreeTextDefinition
	FunnelDefinition() DashboardWidgetFunnelDefinitionOutputReference
	FunnelDefinitionInput() *DashboardWidgetGroupDefinitionWidgetFunnelDefinition
	GeomapDefinition() DashboardWidgetGeomapDefinitionOutputReference
	GeomapDefinitionInput() *DashboardWidgetGroupDefinitionWidgetGeomapDefinition
	HeatmapDefinition() DashboardWidgetHeatmapDefinitionOutputReference
	HeatmapDefinitionInput() *DashboardWidgetGroupDefinitionWidgetHeatmapDefinition
	HostmapDefinition() DashboardWidgetHostmapDefinitionOutputReference
	HostmapDefinitionInput() *DashboardWidgetGroupDefinitionWidgetHostmapDefinition
	Id() *float64
	SetId(val *float64)
	IdInput() *float64
	IframeDefinition() DashboardWidgetIframeDefinitionOutputReference
	IframeDefinitionInput() *DashboardWidgetGroupDefinitionWidgetIframeDefinition
	ImageDefinition() DashboardWidgetImageDefinitionOutputReference
	ImageDefinitionInput() *DashboardWidgetGroupDefinitionWidgetImageDefinition
	InternalValue() interface{}
	SetInternalValue(val interface{})
	ListStreamDefinition() DashboardWidgetListStreamDefinitionOutputReference
	ListStreamDefinitionInput() *DashboardWidgetGroupDefinitionWidgetListStreamDefinition
	LogStreamDefinition() DashboardWidgetLogStreamDefinitionOutputReference
	LogStreamDefinitionInput() *DashboardWidgetGroupDefinitionWidgetLogStreamDefinition
	ManageStatusDefinition() DashboardWidgetManageStatusDefinitionOutputReference
	ManageStatusDefinitionInput() *DashboardWidgetGroupDefinitionWidgetManageStatusDefinition
	NoteDefinition() DashboardWidgetNoteDefinitionOutputReference
	NoteDefinitionInput() *DashboardWidgetGroupDefinitionWidgetNoteDefinition
	PointPlotDefinition() DashboardWidgetPointPlotDefinitionOutputReference
	PointPlotDefinitionInput() *DashboardWidgetGroupDefinitionWidgetPointPlotDefinition
	ProductAnalyticsFunnelDefinition() DashboardWidgetProductAnalyticsFunnelDefinitionOutputReference
	ProductAnalyticsFunnelDefinitionInput() *DashboardWidgetGroupDefinitionWidgetProductAnalyticsFunnelDefinition
	QueryTableDefinition() DashboardWidgetQueryTableDefinitionOutputReference
	QueryTableDefinitionInput() *DashboardWidgetGroupDefinitionWidgetQueryTableDefinition
	QueryValueDefinition() DashboardWidgetQueryValueDefinitionOutputReference
	QueryValueDefinitionInput() *DashboardWidgetGroupDefinitionWidgetQueryValueDefinition
	RetentionCurveDefinition() DashboardWidgetRetentionCurveDefinitionOutputReference
	RetentionCurveDefinitionInput() *DashboardWidgetGroupDefinitionWidgetRetentionCurveDefinition
	RunWorkflowDefinition() DashboardWidgetRunWorkflowDefinitionOutputReference
	RunWorkflowDefinitionInput() *DashboardWidgetGroupDefinitionWidgetRunWorkflowDefinition
	SankeyDefinition() DashboardWidgetSankeyDefinitionOutputReference
	SankeyDefinitionInput() *DashboardWidgetGroupDefinitionWidgetSankeyDefinition
	ScatterplotDefinition() DashboardWidgetScatterplotDefinitionOutputReference
	ScatterplotDefinitionInput() *DashboardWidgetGroupDefinitionWidgetScatterplotDefinition
	ServiceLevelObjectiveDefinition() DashboardWidgetServiceLevelObjectiveDefinitionOutputReference
	ServiceLevelObjectiveDefinitionInput() *DashboardWidgetGroupDefinitionWidgetServiceLevelObjectiveDefinition
	ServicemapDefinition() DashboardWidgetServicemapDefinitionOutputReference
	ServicemapDefinitionInput() *DashboardWidgetGroupDefinitionWidgetServicemapDefinition
	SloListDefinition() DashboardWidgetSloListDefinitionOutputReference
	SloListDefinitionInput() *DashboardWidgetGroupDefinitionWidgetSloListDefinition
	SunburstDefinition() DashboardWidgetSunburstDefinitionOutputReference
	SunburstDefinitionInput() *DashboardWidgetGroupDefinitionWidgetSunburstDefinition
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
	TimeseriesDefinition() DashboardWidgetTimeseriesDefinitionOutputReference
	TimeseriesDefinitionInput() *DashboardWidgetGroupDefinitionWidgetTimeseriesDefinition
	ToplistDefinition() DashboardWidgetToplistDefinitionOutputReference
	ToplistDefinitionInput() *DashboardWidgetGroupDefinitionWidgetToplistDefinition
	TopologyMapDefinition() DashboardWidgetTopologyMapDefinitionOutputReference
	TopologyMapDefinitionInput() *DashboardWidgetGroupDefinitionWidgetTopologyMapDefinition
	TraceServiceDefinition() DashboardWidgetTraceServiceDefinitionOutputReference
	TraceServiceDefinitionInput() *DashboardWidgetGroupDefinitionWidgetTraceServiceDefinition
	TreemapDefinition() DashboardWidgetTreemapDefinitionOutputReference
	TreemapDefinitionInput() *DashboardWidgetGroupDefinitionWidgetTreemapDefinition
	WidgetLayout() DashboardWidgetWidgetLayoutOutputReference
	WidgetLayoutInput() *DashboardWidgetGroupDefinitionWidgetWidgetLayout
	WildcardDefinition() DashboardWidgetWildcardDefinitionOutputReference
	WildcardDefinitionInput() *DashboardWidgetGroupDefinitionWidgetWildcardDefinition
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
	PutAlertGraphDefinition(value *DashboardWidgetGroupDefinitionWidgetAlertGraphDefinition)
	PutAlertValueDefinition(value *DashboardWidgetGroupDefinitionWidgetAlertValueDefinition)
	PutBarChartDefinition(value *DashboardWidgetGroupDefinitionWidgetBarChartDefinition)
	PutChangeDefinition(value *DashboardWidgetGroupDefinitionWidgetChangeDefinition)
	PutCheckStatusDefinition(value *DashboardWidgetGroupDefinitionWidgetCheckStatusDefinition)
	PutCohortDefinition(value *DashboardWidgetGroupDefinitionWidgetCohortDefinition)
	PutDistributionDefinition(value *DashboardWidgetGroupDefinitionWidgetDistributionDefinition)
	PutEmbeddedAppDefinition(value *DashboardWidgetGroupDefinitionWidgetEmbeddedAppDefinition)
	PutEventStreamDefinition(value *DashboardWidgetGroupDefinitionWidgetEventStreamDefinition)
	PutEventTimelineDefinition(value *DashboardWidgetGroupDefinitionWidgetEventTimelineDefinition)
	PutFreeTextDefinition(value *DashboardWidgetGroupDefinitionWidgetFreeTextDefinition)
	PutFunnelDefinition(value *DashboardWidgetGroupDefinitionWidgetFunnelDefinition)
	PutGeomapDefinition(value *DashboardWidgetGroupDefinitionWidgetGeomapDefinition)
	PutHeatmapDefinition(value *DashboardWidgetGroupDefinitionWidgetHeatmapDefinition)
	PutHostmapDefinition(value *DashboardWidgetGroupDefinitionWidgetHostmapDefinition)
	PutIframeDefinition(value *DashboardWidgetGroupDefinitionWidgetIframeDefinition)
	PutImageDefinition(value *DashboardWidgetGroupDefinitionWidgetImageDefinition)
	PutListStreamDefinition(value *DashboardWidgetGroupDefinitionWidgetListStreamDefinition)
	PutLogStreamDefinition(value *DashboardWidgetGroupDefinitionWidgetLogStreamDefinition)
	PutManageStatusDefinition(value *DashboardWidgetGroupDefinitionWidgetManageStatusDefinition)
	PutNoteDefinition(value *DashboardWidgetGroupDefinitionWidgetNoteDefinition)
	PutPointPlotDefinition(value *DashboardWidgetGroupDefinitionWidgetPointPlotDefinition)
	PutProductAnalyticsFunnelDefinition(value *DashboardWidgetGroupDefinitionWidgetProductAnalyticsFunnelDefinition)
	PutQueryTableDefinition(value *DashboardWidgetGroupDefinitionWidgetQueryTableDefinition)
	PutQueryValueDefinition(value *DashboardWidgetGroupDefinitionWidgetQueryValueDefinition)
	PutRetentionCurveDefinition(value *DashboardWidgetGroupDefinitionWidgetRetentionCurveDefinition)
	PutRunWorkflowDefinition(value *DashboardWidgetGroupDefinitionWidgetRunWorkflowDefinition)
	PutSankeyDefinition(value *DashboardWidgetGroupDefinitionWidgetSankeyDefinition)
	PutScatterplotDefinition(value *DashboardWidgetGroupDefinitionWidgetScatterplotDefinition)
	PutServiceLevelObjectiveDefinition(value *DashboardWidgetGroupDefinitionWidgetServiceLevelObjectiveDefinition)
	PutServicemapDefinition(value *DashboardWidgetGroupDefinitionWidgetServicemapDefinition)
	PutSloListDefinition(value *DashboardWidgetGroupDefinitionWidgetSloListDefinition)
	PutSunburstDefinition(value *DashboardWidgetGroupDefinitionWidgetSunburstDefinition)
	PutTimeseriesDefinition(value *DashboardWidgetGroupDefinitionWidgetTimeseriesDefinition)
	PutToplistDefinition(value *DashboardWidgetGroupDefinitionWidgetToplistDefinition)
	PutTopologyMapDefinition(value *DashboardWidgetGroupDefinitionWidgetTopologyMapDefinition)
	PutTraceServiceDefinition(value *DashboardWidgetGroupDefinitionWidgetTraceServiceDefinition)
	PutTreemapDefinition(value *DashboardWidgetGroupDefinitionWidgetTreemapDefinition)
	PutWidgetLayout(value *DashboardWidgetGroupDefinitionWidgetWidgetLayout)
	PutWildcardDefinition(value *DashboardWidgetGroupDefinitionWidgetWildcardDefinition)
	ResetAlertGraphDefinition()
	ResetAlertValueDefinition()
	ResetBarChartDefinition()
	ResetChangeDefinition()
	ResetCheckStatusDefinition()
	ResetCohortDefinition()
	ResetDistributionDefinition()
	ResetEmbeddedAppDefinition()
	ResetEventStreamDefinition()
	ResetEventTimelineDefinition()
	ResetFreeTextDefinition()
	ResetFunnelDefinition()
	ResetGeomapDefinition()
	ResetHeatmapDefinition()
	ResetHostmapDefinition()
	ResetId()
	ResetIframeDefinition()
	ResetImageDefinition()
	ResetListStreamDefinition()
	ResetLogStreamDefinition()
	ResetManageStatusDefinition()
	ResetNoteDefinition()
	ResetPointPlotDefinition()
	ResetProductAnalyticsFunnelDefinition()
	ResetQueryTableDefinition()
	ResetQueryValueDefinition()
	ResetRetentionCurveDefinition()
	ResetRunWorkflowDefinition()
	ResetSankeyDefinition()
	ResetScatterplotDefinition()
	ResetServiceLevelObjectiveDefinition()
	ResetServicemapDefinition()
	ResetSloListDefinition()
	ResetSunburstDefinition()
	ResetTimeseriesDefinition()
	ResetToplistDefinition()
	ResetTopologyMapDefinition()
	ResetTraceServiceDefinition()
	ResetTreemapDefinition()
	ResetWidgetLayout()
	ResetWildcardDefinition()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for DashboardWidgetGroupDefinitionWidgetOutputReference
type jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) AlertGraphDefinition() DashboardWidgetAlertGraphDefinitionOutputReference {
	var returns DashboardWidgetAlertGraphDefinitionOutputReference
	_jsii_.Get(
		j,
		"alertGraphDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) AlertGraphDefinitionInput() *DashboardWidgetGroupDefinitionWidgetAlertGraphDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetAlertGraphDefinition
	_jsii_.Get(
		j,
		"alertGraphDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) AlertValueDefinition() DashboardWidgetAlertValueDefinitionOutputReference {
	var returns DashboardWidgetAlertValueDefinitionOutputReference
	_jsii_.Get(
		j,
		"alertValueDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) AlertValueDefinitionInput() *DashboardWidgetGroupDefinitionWidgetAlertValueDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetAlertValueDefinition
	_jsii_.Get(
		j,
		"alertValueDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) BarChartDefinition() DashboardWidgetBarChartDefinitionOutputReference {
	var returns DashboardWidgetBarChartDefinitionOutputReference
	_jsii_.Get(
		j,
		"barChartDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) BarChartDefinitionInput() *DashboardWidgetGroupDefinitionWidgetBarChartDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetBarChartDefinition
	_jsii_.Get(
		j,
		"barChartDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ChangeDefinition() DashboardWidgetChangeDefinitionOutputReference {
	var returns DashboardWidgetChangeDefinitionOutputReference
	_jsii_.Get(
		j,
		"changeDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ChangeDefinitionInput() *DashboardWidgetGroupDefinitionWidgetChangeDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetChangeDefinition
	_jsii_.Get(
		j,
		"changeDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) CheckStatusDefinition() DashboardWidgetCheckStatusDefinitionOutputReference {
	var returns DashboardWidgetCheckStatusDefinitionOutputReference
	_jsii_.Get(
		j,
		"checkStatusDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) CheckStatusDefinitionInput() *DashboardWidgetGroupDefinitionWidgetCheckStatusDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetCheckStatusDefinition
	_jsii_.Get(
		j,
		"checkStatusDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) CohortDefinition() DashboardWidgetCohortDefinitionOutputReference {
	var returns DashboardWidgetCohortDefinitionOutputReference
	_jsii_.Get(
		j,
		"cohortDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) CohortDefinitionInput() *DashboardWidgetGroupDefinitionWidgetCohortDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetCohortDefinition
	_jsii_.Get(
		j,
		"cohortDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) DistributionDefinition() DashboardWidgetDistributionDefinitionOutputReference {
	var returns DashboardWidgetDistributionDefinitionOutputReference
	_jsii_.Get(
		j,
		"distributionDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) DistributionDefinitionInput() *DashboardWidgetGroupDefinitionWidgetDistributionDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetDistributionDefinition
	_jsii_.Get(
		j,
		"distributionDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) EmbeddedAppDefinition() DashboardWidgetEmbeddedAppDefinitionOutputReference {
	var returns DashboardWidgetEmbeddedAppDefinitionOutputReference
	_jsii_.Get(
		j,
		"embeddedAppDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) EmbeddedAppDefinitionInput() *DashboardWidgetGroupDefinitionWidgetEmbeddedAppDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetEmbeddedAppDefinition
	_jsii_.Get(
		j,
		"embeddedAppDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) EventStreamDefinition() DashboardWidgetEventStreamDefinitionOutputReference {
	var returns DashboardWidgetEventStreamDefinitionOutputReference
	_jsii_.Get(
		j,
		"eventStreamDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) EventStreamDefinitionInput() *DashboardWidgetGroupDefinitionWidgetEventStreamDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetEventStreamDefinition
	_jsii_.Get(
		j,
		"eventStreamDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) EventTimelineDefinition() DashboardWidgetEventTimelineDefinitionOutputReference {
	var returns DashboardWidgetEventTimelineDefinitionOutputReference
	_jsii_.Get(
		j,
		"eventTimelineDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) EventTimelineDefinitionInput() *DashboardWidgetGroupDefinitionWidgetEventTimelineDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetEventTimelineDefinition
	_jsii_.Get(
		j,
		"eventTimelineDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) FreeTextDefinition() DashboardWidgetFreeTextDefinitionOutputReference {
	var returns DashboardWidgetFreeTextDefinitionOutputReference
	_jsii_.Get(
		j,
		"freeTextDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) FreeTextDefinitionInput() *DashboardWidgetGroupDefinitionWidgetFreeTextDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetFreeTextDefinition
	_jsii_.Get(
		j,
		"freeTextDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) FunnelDefinition() DashboardWidgetFunnelDefinitionOutputReference {
	var returns DashboardWidgetFunnelDefinitionOutputReference
	_jsii_.Get(
		j,
		"funnelDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) FunnelDefinitionInput() *DashboardWidgetGroupDefinitionWidgetFunnelDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetFunnelDefinition
	_jsii_.Get(
		j,
		"funnelDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) GeomapDefinition() DashboardWidgetGeomapDefinitionOutputReference {
	var returns DashboardWidgetGeomapDefinitionOutputReference
	_jsii_.Get(
		j,
		"geomapDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) GeomapDefinitionInput() *DashboardWidgetGroupDefinitionWidgetGeomapDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetGeomapDefinition
	_jsii_.Get(
		j,
		"geomapDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) HeatmapDefinition() DashboardWidgetHeatmapDefinitionOutputReference {
	var returns DashboardWidgetHeatmapDefinitionOutputReference
	_jsii_.Get(
		j,
		"heatmapDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) HeatmapDefinitionInput() *DashboardWidgetGroupDefinitionWidgetHeatmapDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetHeatmapDefinition
	_jsii_.Get(
		j,
		"heatmapDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) HostmapDefinition() DashboardWidgetHostmapDefinitionOutputReference {
	var returns DashboardWidgetHostmapDefinitionOutputReference
	_jsii_.Get(
		j,
		"hostmapDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) HostmapDefinitionInput() *DashboardWidgetGroupDefinitionWidgetHostmapDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetHostmapDefinition
	_jsii_.Get(
		j,
		"hostmapDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) Id() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) IdInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"idInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) IframeDefinition() DashboardWidgetIframeDefinitionOutputReference {
	var returns DashboardWidgetIframeDefinitionOutputReference
	_jsii_.Get(
		j,
		"iframeDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) IframeDefinitionInput() *DashboardWidgetGroupDefinitionWidgetIframeDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetIframeDefinition
	_jsii_.Get(
		j,
		"iframeDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ImageDefinition() DashboardWidgetImageDefinitionOutputReference {
	var returns DashboardWidgetImageDefinitionOutputReference
	_jsii_.Get(
		j,
		"imageDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ImageDefinitionInput() *DashboardWidgetGroupDefinitionWidgetImageDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetImageDefinition
	_jsii_.Get(
		j,
		"imageDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ListStreamDefinition() DashboardWidgetListStreamDefinitionOutputReference {
	var returns DashboardWidgetListStreamDefinitionOutputReference
	_jsii_.Get(
		j,
		"listStreamDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ListStreamDefinitionInput() *DashboardWidgetGroupDefinitionWidgetListStreamDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetListStreamDefinition
	_jsii_.Get(
		j,
		"listStreamDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) LogStreamDefinition() DashboardWidgetLogStreamDefinitionOutputReference {
	var returns DashboardWidgetLogStreamDefinitionOutputReference
	_jsii_.Get(
		j,
		"logStreamDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) LogStreamDefinitionInput() *DashboardWidgetGroupDefinitionWidgetLogStreamDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetLogStreamDefinition
	_jsii_.Get(
		j,
		"logStreamDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ManageStatusDefinition() DashboardWidgetManageStatusDefinitionOutputReference {
	var returns DashboardWidgetManageStatusDefinitionOutputReference
	_jsii_.Get(
		j,
		"manageStatusDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ManageStatusDefinitionInput() *DashboardWidgetGroupDefinitionWidgetManageStatusDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetManageStatusDefinition
	_jsii_.Get(
		j,
		"manageStatusDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) NoteDefinition() DashboardWidgetNoteDefinitionOutputReference {
	var returns DashboardWidgetNoteDefinitionOutputReference
	_jsii_.Get(
		j,
		"noteDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) NoteDefinitionInput() *DashboardWidgetGroupDefinitionWidgetNoteDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetNoteDefinition
	_jsii_.Get(
		j,
		"noteDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PointPlotDefinition() DashboardWidgetPointPlotDefinitionOutputReference {
	var returns DashboardWidgetPointPlotDefinitionOutputReference
	_jsii_.Get(
		j,
		"pointPlotDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PointPlotDefinitionInput() *DashboardWidgetGroupDefinitionWidgetPointPlotDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetPointPlotDefinition
	_jsii_.Get(
		j,
		"pointPlotDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ProductAnalyticsFunnelDefinition() DashboardWidgetProductAnalyticsFunnelDefinitionOutputReference {
	var returns DashboardWidgetProductAnalyticsFunnelDefinitionOutputReference
	_jsii_.Get(
		j,
		"productAnalyticsFunnelDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ProductAnalyticsFunnelDefinitionInput() *DashboardWidgetGroupDefinitionWidgetProductAnalyticsFunnelDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetProductAnalyticsFunnelDefinition
	_jsii_.Get(
		j,
		"productAnalyticsFunnelDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) QueryTableDefinition() DashboardWidgetQueryTableDefinitionOutputReference {
	var returns DashboardWidgetQueryTableDefinitionOutputReference
	_jsii_.Get(
		j,
		"queryTableDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) QueryTableDefinitionInput() *DashboardWidgetGroupDefinitionWidgetQueryTableDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetQueryTableDefinition
	_jsii_.Get(
		j,
		"queryTableDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) QueryValueDefinition() DashboardWidgetQueryValueDefinitionOutputReference {
	var returns DashboardWidgetQueryValueDefinitionOutputReference
	_jsii_.Get(
		j,
		"queryValueDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) QueryValueDefinitionInput() *DashboardWidgetGroupDefinitionWidgetQueryValueDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetQueryValueDefinition
	_jsii_.Get(
		j,
		"queryValueDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) RetentionCurveDefinition() DashboardWidgetRetentionCurveDefinitionOutputReference {
	var returns DashboardWidgetRetentionCurveDefinitionOutputReference
	_jsii_.Get(
		j,
		"retentionCurveDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) RetentionCurveDefinitionInput() *DashboardWidgetGroupDefinitionWidgetRetentionCurveDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetRetentionCurveDefinition
	_jsii_.Get(
		j,
		"retentionCurveDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) RunWorkflowDefinition() DashboardWidgetRunWorkflowDefinitionOutputReference {
	var returns DashboardWidgetRunWorkflowDefinitionOutputReference
	_jsii_.Get(
		j,
		"runWorkflowDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) RunWorkflowDefinitionInput() *DashboardWidgetGroupDefinitionWidgetRunWorkflowDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetRunWorkflowDefinition
	_jsii_.Get(
		j,
		"runWorkflowDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) SankeyDefinition() DashboardWidgetSankeyDefinitionOutputReference {
	var returns DashboardWidgetSankeyDefinitionOutputReference
	_jsii_.Get(
		j,
		"sankeyDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) SankeyDefinitionInput() *DashboardWidgetGroupDefinitionWidgetSankeyDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetSankeyDefinition
	_jsii_.Get(
		j,
		"sankeyDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ScatterplotDefinition() DashboardWidgetScatterplotDefinitionOutputReference {
	var returns DashboardWidgetScatterplotDefinitionOutputReference
	_jsii_.Get(
		j,
		"scatterplotDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ScatterplotDefinitionInput() *DashboardWidgetGroupDefinitionWidgetScatterplotDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetScatterplotDefinition
	_jsii_.Get(
		j,
		"scatterplotDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ServiceLevelObjectiveDefinition() DashboardWidgetServiceLevelObjectiveDefinitionOutputReference {
	var returns DashboardWidgetServiceLevelObjectiveDefinitionOutputReference
	_jsii_.Get(
		j,
		"serviceLevelObjectiveDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ServiceLevelObjectiveDefinitionInput() *DashboardWidgetGroupDefinitionWidgetServiceLevelObjectiveDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetServiceLevelObjectiveDefinition
	_jsii_.Get(
		j,
		"serviceLevelObjectiveDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ServicemapDefinition() DashboardWidgetServicemapDefinitionOutputReference {
	var returns DashboardWidgetServicemapDefinitionOutputReference
	_jsii_.Get(
		j,
		"servicemapDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ServicemapDefinitionInput() *DashboardWidgetGroupDefinitionWidgetServicemapDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetServicemapDefinition
	_jsii_.Get(
		j,
		"servicemapDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) SloListDefinition() DashboardWidgetSloListDefinitionOutputReference {
	var returns DashboardWidgetSloListDefinitionOutputReference
	_jsii_.Get(
		j,
		"sloListDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) SloListDefinitionInput() *DashboardWidgetGroupDefinitionWidgetSloListDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetSloListDefinition
	_jsii_.Get(
		j,
		"sloListDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) SunburstDefinition() DashboardWidgetSunburstDefinitionOutputReference {
	var returns DashboardWidgetSunburstDefinitionOutputReference
	_jsii_.Get(
		j,
		"sunburstDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) SunburstDefinitionInput() *DashboardWidgetGroupDefinitionWidgetSunburstDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetSunburstDefinition
	_jsii_.Get(
		j,
		"sunburstDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) TimeseriesDefinition() DashboardWidgetTimeseriesDefinitionOutputReference {
	var returns DashboardWidgetTimeseriesDefinitionOutputReference
	_jsii_.Get(
		j,
		"timeseriesDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) TimeseriesDefinitionInput() *DashboardWidgetGroupDefinitionWidgetTimeseriesDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetTimeseriesDefinition
	_jsii_.Get(
		j,
		"timeseriesDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ToplistDefinition() DashboardWidgetToplistDefinitionOutputReference {
	var returns DashboardWidgetToplistDefinitionOutputReference
	_jsii_.Get(
		j,
		"toplistDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ToplistDefinitionInput() *DashboardWidgetGroupDefinitionWidgetToplistDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetToplistDefinition
	_jsii_.Get(
		j,
		"toplistDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) TopologyMapDefinition() DashboardWidgetTopologyMapDefinitionOutputReference {
	var returns DashboardWidgetTopologyMapDefinitionOutputReference
	_jsii_.Get(
		j,
		"topologyMapDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) TopologyMapDefinitionInput() *DashboardWidgetGroupDefinitionWidgetTopologyMapDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetTopologyMapDefinition
	_jsii_.Get(
		j,
		"topologyMapDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) TraceServiceDefinition() DashboardWidgetTraceServiceDefinitionOutputReference {
	var returns DashboardWidgetTraceServiceDefinitionOutputReference
	_jsii_.Get(
		j,
		"traceServiceDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) TraceServiceDefinitionInput() *DashboardWidgetGroupDefinitionWidgetTraceServiceDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetTraceServiceDefinition
	_jsii_.Get(
		j,
		"traceServiceDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) TreemapDefinition() DashboardWidgetTreemapDefinitionOutputReference {
	var returns DashboardWidgetTreemapDefinitionOutputReference
	_jsii_.Get(
		j,
		"treemapDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) TreemapDefinitionInput() *DashboardWidgetGroupDefinitionWidgetTreemapDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetTreemapDefinition
	_jsii_.Get(
		j,
		"treemapDefinitionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) WidgetLayout() DashboardWidgetWidgetLayoutOutputReference {
	var returns DashboardWidgetWidgetLayoutOutputReference
	_jsii_.Get(
		j,
		"widgetLayout",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) WidgetLayoutInput() *DashboardWidgetGroupDefinitionWidgetWidgetLayout {
	var returns *DashboardWidgetGroupDefinitionWidgetWidgetLayout
	_jsii_.Get(
		j,
		"widgetLayoutInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) WildcardDefinition() DashboardWidgetWildcardDefinitionOutputReference {
	var returns DashboardWidgetWildcardDefinitionOutputReference
	_jsii_.Get(
		j,
		"wildcardDefinition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) WildcardDefinitionInput() *DashboardWidgetGroupDefinitionWidgetWildcardDefinition {
	var returns *DashboardWidgetGroupDefinitionWidgetWildcardDefinition
	_jsii_.Get(
		j,
		"wildcardDefinitionInput",
		&returns,
	)
	return returns
}


func NewDashboardWidgetGroupDefinitionWidgetOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) DashboardWidgetGroupDefinitionWidgetOutputReference {
	_init_.Initialize()

	if err := validateNewDashboardWidgetGroupDefinitionWidgetOutputReferenceParameters(terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet); err != nil {
		panic(err)
	}
	j := jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.dashboard.DashboardWidgetGroupDefinitionWidgetOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		&j,
	)

	return &j
}

func NewDashboardWidgetGroupDefinitionWidgetOutputReference_Override(d DashboardWidgetGroupDefinitionWidgetOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.dashboard.DashboardWidgetGroupDefinitionWidgetOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		d,
	)
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference)SetId(val *float64) {
	if err := j.validateSetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"id",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutAlertGraphDefinition(value *DashboardWidgetGroupDefinitionWidgetAlertGraphDefinition) {
	if err := d.validatePutAlertGraphDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putAlertGraphDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutAlertValueDefinition(value *DashboardWidgetGroupDefinitionWidgetAlertValueDefinition) {
	if err := d.validatePutAlertValueDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putAlertValueDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutBarChartDefinition(value *DashboardWidgetGroupDefinitionWidgetBarChartDefinition) {
	if err := d.validatePutBarChartDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putBarChartDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutChangeDefinition(value *DashboardWidgetGroupDefinitionWidgetChangeDefinition) {
	if err := d.validatePutChangeDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putChangeDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutCheckStatusDefinition(value *DashboardWidgetGroupDefinitionWidgetCheckStatusDefinition) {
	if err := d.validatePutCheckStatusDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putCheckStatusDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutCohortDefinition(value *DashboardWidgetGroupDefinitionWidgetCohortDefinition) {
	if err := d.validatePutCohortDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putCohortDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutDistributionDefinition(value *DashboardWidgetGroupDefinitionWidgetDistributionDefinition) {
	if err := d.validatePutDistributionDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putDistributionDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutEmbeddedAppDefinition(value *DashboardWidgetGroupDefinitionWidgetEmbeddedAppDefinition) {
	if err := d.validatePutEmbeddedAppDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putEmbeddedAppDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutEventStreamDefinition(value *DashboardWidgetGroupDefinitionWidgetEventStreamDefinition) {
	if err := d.validatePutEventStreamDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putEventStreamDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutEventTimelineDefinition(value *DashboardWidgetGroupDefinitionWidgetEventTimelineDefinition) {
	if err := d.validatePutEventTimelineDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putEventTimelineDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutFreeTextDefinition(value *DashboardWidgetGroupDefinitionWidgetFreeTextDefinition) {
	if err := d.validatePutFreeTextDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putFreeTextDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutFunnelDefinition(value *DashboardWidgetGroupDefinitionWidgetFunnelDefinition) {
	if err := d.validatePutFunnelDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putFunnelDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutGeomapDefinition(value *DashboardWidgetGroupDefinitionWidgetGeomapDefinition) {
	if err := d.validatePutGeomapDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putGeomapDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutHeatmapDefinition(value *DashboardWidgetGroupDefinitionWidgetHeatmapDefinition) {
	if err := d.validatePutHeatmapDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putHeatmapDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutHostmapDefinition(value *DashboardWidgetGroupDefinitionWidgetHostmapDefinition) {
	if err := d.validatePutHostmapDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putHostmapDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutIframeDefinition(value *DashboardWidgetGroupDefinitionWidgetIframeDefinition) {
	if err := d.validatePutIframeDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putIframeDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutImageDefinition(value *DashboardWidgetGroupDefinitionWidgetImageDefinition) {
	if err := d.validatePutImageDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putImageDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutListStreamDefinition(value *DashboardWidgetGroupDefinitionWidgetListStreamDefinition) {
	if err := d.validatePutListStreamDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putListStreamDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutLogStreamDefinition(value *DashboardWidgetGroupDefinitionWidgetLogStreamDefinition) {
	if err := d.validatePutLogStreamDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putLogStreamDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutManageStatusDefinition(value *DashboardWidgetGroupDefinitionWidgetManageStatusDefinition) {
	if err := d.validatePutManageStatusDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putManageStatusDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutNoteDefinition(value *DashboardWidgetGroupDefinitionWidgetNoteDefinition) {
	if err := d.validatePutNoteDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putNoteDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutPointPlotDefinition(value *DashboardWidgetGroupDefinitionWidgetPointPlotDefinition) {
	if err := d.validatePutPointPlotDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putPointPlotDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutProductAnalyticsFunnelDefinition(value *DashboardWidgetGroupDefinitionWidgetProductAnalyticsFunnelDefinition) {
	if err := d.validatePutProductAnalyticsFunnelDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putProductAnalyticsFunnelDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutQueryTableDefinition(value *DashboardWidgetGroupDefinitionWidgetQueryTableDefinition) {
	if err := d.validatePutQueryTableDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putQueryTableDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutQueryValueDefinition(value *DashboardWidgetGroupDefinitionWidgetQueryValueDefinition) {
	if err := d.validatePutQueryValueDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putQueryValueDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutRetentionCurveDefinition(value *DashboardWidgetGroupDefinitionWidgetRetentionCurveDefinition) {
	if err := d.validatePutRetentionCurveDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putRetentionCurveDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutRunWorkflowDefinition(value *DashboardWidgetGroupDefinitionWidgetRunWorkflowDefinition) {
	if err := d.validatePutRunWorkflowDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putRunWorkflowDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutSankeyDefinition(value *DashboardWidgetGroupDefinitionWidgetSankeyDefinition) {
	if err := d.validatePutSankeyDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putSankeyDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutScatterplotDefinition(value *DashboardWidgetGroupDefinitionWidgetScatterplotDefinition) {
	if err := d.validatePutScatterplotDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putScatterplotDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutServiceLevelObjectiveDefinition(value *DashboardWidgetGroupDefinitionWidgetServiceLevelObjectiveDefinition) {
	if err := d.validatePutServiceLevelObjectiveDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putServiceLevelObjectiveDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutServicemapDefinition(value *DashboardWidgetGroupDefinitionWidgetServicemapDefinition) {
	if err := d.validatePutServicemapDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putServicemapDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutSloListDefinition(value *DashboardWidgetGroupDefinitionWidgetSloListDefinition) {
	if err := d.validatePutSloListDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putSloListDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutSunburstDefinition(value *DashboardWidgetGroupDefinitionWidgetSunburstDefinition) {
	if err := d.validatePutSunburstDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putSunburstDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutTimeseriesDefinition(value *DashboardWidgetGroupDefinitionWidgetTimeseriesDefinition) {
	if err := d.validatePutTimeseriesDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putTimeseriesDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutToplistDefinition(value *DashboardWidgetGroupDefinitionWidgetToplistDefinition) {
	if err := d.validatePutToplistDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putToplistDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutTopologyMapDefinition(value *DashboardWidgetGroupDefinitionWidgetTopologyMapDefinition) {
	if err := d.validatePutTopologyMapDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putTopologyMapDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutTraceServiceDefinition(value *DashboardWidgetGroupDefinitionWidgetTraceServiceDefinition) {
	if err := d.validatePutTraceServiceDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putTraceServiceDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutTreemapDefinition(value *DashboardWidgetGroupDefinitionWidgetTreemapDefinition) {
	if err := d.validatePutTreemapDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putTreemapDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutWidgetLayout(value *DashboardWidgetGroupDefinitionWidgetWidgetLayout) {
	if err := d.validatePutWidgetLayoutParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putWidgetLayout",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) PutWildcardDefinition(value *DashboardWidgetGroupDefinitionWidgetWildcardDefinition) {
	if err := d.validatePutWildcardDefinitionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putWildcardDefinition",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetAlertGraphDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetAlertGraphDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetAlertValueDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetAlertValueDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetBarChartDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetBarChartDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetChangeDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetChangeDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetCheckStatusDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetCheckStatusDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetCohortDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetCohortDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetDistributionDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetDistributionDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetEmbeddedAppDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetEmbeddedAppDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetEventStreamDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetEventStreamDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetEventTimelineDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetEventTimelineDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetFreeTextDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetFreeTextDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetFunnelDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetFunnelDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetGeomapDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetGeomapDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetHeatmapDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetHeatmapDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetHostmapDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetHostmapDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetId() {
	_jsii_.InvokeVoid(
		d,
		"resetId",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetIframeDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetIframeDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetImageDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetImageDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetListStreamDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetListStreamDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetLogStreamDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetLogStreamDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetManageStatusDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetManageStatusDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetNoteDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetNoteDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetPointPlotDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetPointPlotDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetProductAnalyticsFunnelDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetProductAnalyticsFunnelDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetQueryTableDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetQueryTableDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetQueryValueDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetQueryValueDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetRetentionCurveDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetRetentionCurveDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetRunWorkflowDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetRunWorkflowDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetSankeyDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetSankeyDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetScatterplotDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetScatterplotDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetServiceLevelObjectiveDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetServiceLevelObjectiveDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetServicemapDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetServicemapDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetSloListDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetSloListDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetSunburstDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetSunburstDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetTimeseriesDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetTimeseriesDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetToplistDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetToplistDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetTopologyMapDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetTopologyMapDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetTraceServiceDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetTraceServiceDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetTreemapDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetTreemapDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetWidgetLayout() {
	_jsii_.InvokeVoid(
		d,
		"resetWidgetLayout",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ResetWildcardDefinition() {
	_jsii_.InvokeVoid(
		d,
		"resetWildcardDefinition",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (d *jsiiProxy_DashboardWidgetGroupDefinitionWidgetOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

