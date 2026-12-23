// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package statuspage

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/statuspage/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

// Represents a {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page datadog_status_page}.
type StatusPage interface {
	cdktn.TerraformResource
	// Experimental.
	CdktfStack() cdktn.TerraformStack
	CompanyLogo() *string
	SetCompanyLogo(val *string)
	CompanyLogoInput() *string
	// Experimental.
	Connection() interface{}
	// Experimental.
	SetConnection(val interface{})
	// Experimental.
	ConstructNodeMetadata() *map[string]interface{}
	// Experimental.
	Count() interface{}
	// Experimental.
	SetCount(val interface{})
	CreatedAt() *string
	CustomDomain() *string
	CustomDomainEnabled() cdktn.IResolvable
	// Experimental.
	DependsOn() *[]*string
	// Experimental.
	SetDependsOn(val *[]*string)
	DomainPrefix() *string
	SetDomainPrefix(val *string)
	DomainPrefixInput() *string
	EmailHeaderImage() *string
	SetEmailHeaderImage(val *string)
	EmailHeaderImageInput() *string
	EmailNotificationsEnabled() interface{}
	SetEmailNotificationsEnabled(val interface{})
	EmailNotificationsEnabledInput() interface{}
	Enabled() cdktn.IResolvable
	Favicon() *string
	SetFavicon(val *string)
	FaviconInput() *string
	// Experimental.
	ForEach() cdktn.ITerraformIterator
	// Experimental.
	SetForEach(val cdktn.ITerraformIterator)
	// Experimental.
	Fqn() *string
	// Experimental.
	FriendlyUniqueId() *string
	Id() *string
	// Experimental.
	Lifecycle() *cdktn.TerraformResourceLifecycle
	// Experimental.
	SetLifecycle(val *cdktn.TerraformResourceLifecycle)
	ModifiedAt() *string
	MsTeamsSubscriptionsEnabled() interface{}
	SetMsTeamsSubscriptionsEnabled(val interface{})
	MsTeamsSubscriptionsEnabledInput() interface{}
	Name() *string
	SetName(val *string)
	NameInput() *string
	// The tree node.
	Node() constructs.Node
	PageUrl() *string
	// Experimental.
	Provider() cdktn.TerraformProvider
	// Experimental.
	SetProvider(val cdktn.TerraformProvider)
	// Experimental.
	Provisioners() *[]interface{}
	// Experimental.
	SetProvisioners(val *[]interface{})
	// Experimental.
	RawOverrides() interface{}
	RssFeedEnabled() interface{}
	SetRssFeedEnabled(val interface{})
	RssFeedEnabledInput() interface{}
	SlackAppIcon() *string
	SetSlackAppIcon(val *string)
	SlackAppIconInput() *string
	SlackSubscriptionsEnabled() interface{}
	SetSlackSubscriptionsEnabled(val interface{})
	SlackSubscriptionsEnabledInput() interface{}
	SubscriptionsEnabled() interface{}
	SetSubscriptionsEnabled(val interface{})
	SubscriptionsEnabledInput() interface{}
	// Experimental.
	TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	Type() *string
	SetType(val *string)
	TypeInput() *string
	VisualizationLayout() *string
	SetVisualizationLayout(val *string)
	VisualizationLayoutInput() *string
	VisualizationType() *string
	SetVisualizationType(val *string)
	VisualizationTypeInput() *string
	// Adds a dependency on another element, rendered in `depends_on` after the existing entries of `dependsOn`.
	// Experimental.
	AddDependsOn(dependency cdktn.ITerraformDependable)
	// Adds a user defined moveTarget string to this resource to be later used in .moveTo(moveTarget) to resolve the location of the move.
	// Experimental.
	AddMoveTarget(moveTarget *string)
	// Experimental.
	AddOverride(path *string, value interface{})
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
	HasResourceMove() interface{}
	// Experimental.
	ImportFrom(id *string, provider cdktn.TerraformProvider)
	// Address of one instance of this resource when it was created with `forEach` or `count`, usable wherever an `fqn` is, e.g. to reach an attribute of that instance with `Fn.lookupNested(res.instanceFqn("key"), ["attr"])`, which renders `type.id["key"].attr`. `Fn.lookupNested(res.fqn, ["key", "attr"])` would render `type.id.key.attr`, which Terraform rejects for `for_each`.
	// Experimental.
	InstanceFqn(key interface{}) *string
	// Experimental.
	InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable
	// Wraps a write-only attribute's already-mapped value so that `ProviderFeature.WRITE_ONLY_ATTRIBUTES` usage is registered at *resolve* time instead of at mutation time (setter/constructor). Called by generated bindings from `synthesizeAttributes()` and `synthesizeHclAttributes()`, e.g. `secret_key_wo: this.markWriteOnlyAttribute(cdktn.stringToTerraform(this._secretKeyWo))`; not intended to be called directly.
	//
	// `undefined` passes through completely unchanged, so the existing
	// undefined-filtering that omits unset attributes from synthesized
	// output (see `resolve()` in `tokens/private/resolve.ts`, and the
	// `value.value !== undefined` filter in generated
	// `synthesizeHclAttributes()`) keeps working untouched. `null` is also
	// passed through unchanged: it already renders as an explicit
	// null-out and must not arm the validation either.
	//
	// Any other value - including one that will itself resolve to nothing
	// (e.g. a `Lazy`/`IResolvable` producer with no value to contribute) -
	// is wrapped in a token whose `resolve()` defers to the real resolver
	// first and registers usage only if what comes back is not
	// `null`/`undefined`; the resolved value is then returned unchanged,
	// so what actually renders is untouched by this wrapper. A producer
	// that resolves to `undefined` therefore neither registers usage nor
	// leaves anything behind in the synthesized attribute - the omission
	// behaves exactly as if the attribute had never been set.
	//
	// Registration goes through `_registerResolveDiscoveredProviderFeatureUsage`
	// rather than `registerProviderFeatureUsage`: usage here is only known at
	// resolve time, and a given element can be resolved across many
	// synthesis passes over its lifetime (repeated `app.synth()` calls,
	// tests reusing a construct tree), so it must represent only the CURRENT
	// pass rather than accumulate forever. Every validation-enabled entry
	// point (`App.synth`; `Testing.synth`/`synthHcl` with validations;
	// `StackSynthesizer.synthesize`) runs a prepare step that deactivates any
	// stale registration and then resolves every element's `toTerraform()`
	// before that same entry point's validations run - see
	// `TerraformStack._runPreparingResolve` - so whatever this closure
	// (re-)registers during that prepare step is always visible to the
	// validation that reads it afterwards, and nothing left over from an
	// earlier pass leaks into the current one.
	// Experimental.
	MarkWriteOnlyAttribute(value interface{}) interface{}
	// Move the resource corresponding to "id" to this resource.
	//
	// Note that the resource being moved from must be marked as moved using its instance function.
	// Experimental.
	MoveFromId(id *string)
	// Moves this resource to the target resource given by moveTarget.
	// Experimental.
	MoveTo(moveTarget *string, index interface{})
	// Moves this resource to the resource corresponding to "id".
	// Experimental.
	MoveToId(id *string)
	// Overrides the auto-generated logical ID with a specific ID.
	// Experimental.
	OverrideLogicalId(newLogicalId *string)
	// Registers a synth-time validation that the project's declared targetVersions admit the given provider-protocol feature family.
	//
	// Called by generated provider bindings when a versioned feature is
	// structurally in use - the element's existence in the construct tree
	// already implies the feature is used, e.g. constructing a
	// `TerraformEphemeralResource` at all - so, unlike
	// `_registerResolveDiscoveredProviderFeatureUsage`, this registration is
	// never deactivated by `_resetResolveDiscoveredProviderFeatureUsage`. Not
	// intended to be called directly by user code. Lives on `TerraformElement`
	// (rather than `TerraformResource`) so it covers any element subclass
	// that needs it.
	// Experimental.
	RegisterProviderFeatureUsage(feature cdktn.ProviderFeature)
	ResetCompanyLogo()
	ResetEmailHeaderImage()
	ResetEmailNotificationsEnabled()
	ResetFavicon()
	ResetMsTeamsSubscriptionsEnabled()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	ResetRssFeedEnabled()
	ResetSlackAppIcon()
	ResetSlackSubscriptionsEnabled()
	ResetSubscriptionsEnabled()
	ResetVisualizationLayout()
	SynthesizeAttributes() *map[string]interface{}
	SynthesizeHclAttributes() *map[string]interface{}
	// Experimental.
	ToHclTerraform() interface{}
	// Experimental.
	ToMetadata() interface{}
	// Returns a string representation of this construct.
	ToString() *string
	// Adds this resource to the terraform JSON output.
	// Experimental.
	ToTerraform() interface{}
	// Applies one or more mixins to this construct.
	//
	// Mixins are applied in order. The list of constructs is captured at the
	// start of the call, so constructs added by a mixin will not be visited.
	// Use multiple `with()` calls if subsequent mixins should apply to added
	// constructs.
	//
	// Returns: This construct for chaining.
	With(mixins ...constructs.IMixin) constructs.IConstruct
}

// The jsii proxy struct for StatusPage
type jsiiProxy_StatusPage struct {
	internal.Type__cdktnTerraformResource
}

func (j *jsiiProxy_StatusPage) CdktfStack() cdktn.TerraformStack {
	var returns cdktn.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) CompanyLogo() *string {
	var returns *string
	_jsii_.Get(
		j,
		"companyLogo",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) CompanyLogoInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"companyLogoInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) Connection() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"connection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) CreatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"createdAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) CustomDomain() *string {
	var returns *string
	_jsii_.Get(
		j,
		"customDomain",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) CustomDomainEnabled() cdktn.IResolvable {
	var returns cdktn.IResolvable
	_jsii_.Get(
		j,
		"customDomainEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) DomainPrefix() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainPrefix",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) DomainPrefixInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainPrefixInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) EmailHeaderImage() *string {
	var returns *string
	_jsii_.Get(
		j,
		"emailHeaderImage",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) EmailHeaderImageInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"emailHeaderImageInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) EmailNotificationsEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"emailNotificationsEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) EmailNotificationsEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"emailNotificationsEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) Enabled() cdktn.IResolvable {
	var returns cdktn.IResolvable
	_jsii_.Get(
		j,
		"enabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) Favicon() *string {
	var returns *string
	_jsii_.Get(
		j,
		"favicon",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) FaviconInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"faviconInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) ForEach() cdktn.ITerraformIterator {
	var returns cdktn.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) Lifecycle() *cdktn.TerraformResourceLifecycle {
	var returns *cdktn.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) ModifiedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"modifiedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) MsTeamsSubscriptionsEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"msTeamsSubscriptionsEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) MsTeamsSubscriptionsEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"msTeamsSubscriptionsEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) NameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) PageUrl() *string {
	var returns *string
	_jsii_.Get(
		j,
		"pageUrl",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) Provider() cdktn.TerraformProvider {
	var returns cdktn.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) Provisioners() *[]interface{} {
	var returns *[]interface{}
	_jsii_.Get(
		j,
		"provisioners",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) RssFeedEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rssFeedEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) RssFeedEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rssFeedEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) SlackAppIcon() *string {
	var returns *string
	_jsii_.Get(
		j,
		"slackAppIcon",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) SlackAppIconInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"slackAppIconInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) SlackSubscriptionsEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"slackSubscriptionsEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) SlackSubscriptionsEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"slackSubscriptionsEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) SubscriptionsEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"subscriptionsEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) SubscriptionsEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"subscriptionsEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata {
	var returns *cdktn.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) Type() *string {
	var returns *string
	_jsii_.Get(
		j,
		"type",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) TypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"typeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) VisualizationLayout() *string {
	var returns *string
	_jsii_.Get(
		j,
		"visualizationLayout",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) VisualizationLayoutInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"visualizationLayoutInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) VisualizationType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"visualizationType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StatusPage) VisualizationTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"visualizationTypeInput",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page datadog_status_page} Resource.
func NewStatusPage(scope constructs.Construct, id *string, config *StatusPageConfig) StatusPage {
	_init_.Initialize()

	if err := validateNewStatusPageParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_StatusPage{}

	_jsii_.Create(
		"@cdktn/provider-datadog.statusPage.StatusPage",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/status_page datadog_status_page} Resource.
func NewStatusPage_Override(s StatusPage, scope constructs.Construct, id *string, config *StatusPageConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.statusPage.StatusPage",
		[]interface{}{scope, id, config},
		s,
	)
}

func (j *jsiiProxy_StatusPage)SetCompanyLogo(val *string) {
	if err := j.validateSetCompanyLogoParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"companyLogo",
		val,
	)
}

func (j *jsiiProxy_StatusPage)SetConnection(val interface{}) {
	if err := j.validateSetConnectionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"connection",
		val,
	)
}

func (j *jsiiProxy_StatusPage)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_StatusPage)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_StatusPage)SetDomainPrefix(val *string) {
	if err := j.validateSetDomainPrefixParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"domainPrefix",
		val,
	)
}

func (j *jsiiProxy_StatusPage)SetEmailHeaderImage(val *string) {
	if err := j.validateSetEmailHeaderImageParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"emailHeaderImage",
		val,
	)
}

func (j *jsiiProxy_StatusPage)SetEmailNotificationsEnabled(val interface{}) {
	if err := j.validateSetEmailNotificationsEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"emailNotificationsEnabled",
		val,
	)
}

func (j *jsiiProxy_StatusPage)SetFavicon(val *string) {
	if err := j.validateSetFaviconParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"favicon",
		val,
	)
}

func (j *jsiiProxy_StatusPage)SetForEach(val cdktn.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_StatusPage)SetLifecycle(val *cdktn.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_StatusPage)SetMsTeamsSubscriptionsEnabled(val interface{}) {
	if err := j.validateSetMsTeamsSubscriptionsEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"msTeamsSubscriptionsEnabled",
		val,
	)
}

func (j *jsiiProxy_StatusPage)SetName(val *string) {
	if err := j.validateSetNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"name",
		val,
	)
}

func (j *jsiiProxy_StatusPage)SetProvider(val cdktn.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_StatusPage)SetProvisioners(val *[]interface{}) {
	if err := j.validateSetProvisionersParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"provisioners",
		val,
	)
}

func (j *jsiiProxy_StatusPage)SetRssFeedEnabled(val interface{}) {
	if err := j.validateSetRssFeedEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"rssFeedEnabled",
		val,
	)
}

func (j *jsiiProxy_StatusPage)SetSlackAppIcon(val *string) {
	if err := j.validateSetSlackAppIconParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"slackAppIcon",
		val,
	)
}

func (j *jsiiProxy_StatusPage)SetSlackSubscriptionsEnabled(val interface{}) {
	if err := j.validateSetSlackSubscriptionsEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"slackSubscriptionsEnabled",
		val,
	)
}

func (j *jsiiProxy_StatusPage)SetSubscriptionsEnabled(val interface{}) {
	if err := j.validateSetSubscriptionsEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"subscriptionsEnabled",
		val,
	)
}

func (j *jsiiProxy_StatusPage)SetType(val *string) {
	if err := j.validateSetTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"type",
		val,
	)
}

func (j *jsiiProxy_StatusPage)SetVisualizationLayout(val *string) {
	if err := j.validateSetVisualizationLayoutParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"visualizationLayout",
		val,
	)
}

func (j *jsiiProxy_StatusPage)SetVisualizationType(val *string) {
	if err := j.validateSetVisualizationTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"visualizationType",
		val,
	)
}

// Generates CDKTN code for importing a StatusPage resource upon running "cdktn plan <stack-name>".
func StatusPage_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktn.TerraformProvider) cdktn.ImportableResource {
	_init_.Initialize()

	if err := validateStatusPage_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktn.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktn/provider-datadog.statusPage.StatusPage",
		"generateConfigForImport",
		[]interface{}{scope, importToId, importFromId, provider},
		&returns,
	)

	return returns
}

// Checks if `x` is a construct.
//
// Use this method instead of `instanceof` to properly detect `Construct`
// instances, even when the construct library is symlinked.
//
// Explanation: in JavaScript, multiple copies of the `constructs` library on
// disk are seen as independent, completely different libraries. As a
// consequence, the class `Construct` in each copy of the `constructs` library
// is seen as a different class, and an instance of one class will not test as
// `instanceof` the other class. `npm install` will not create installations
// like this, but users may manually symlink construct libraries together or
// use a monorepo tool: in those cases, multiple copies of the `constructs`
// library can be accidentally installed, and `instanceof` will behave
// unpredictably. It is safest to avoid using `instanceof`, and using
// this type-testing method instead.
//
// Returns: true if `x` is an object created from a class which extends `Construct`.
func StatusPage_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateStatusPage_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-datadog.statusPage.StatusPage",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func StatusPage_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateStatusPage_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-datadog.statusPage.StatusPage",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func StatusPage_IsTerraformResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateStatusPage_IsTerraformResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-datadog.statusPage.StatusPage",
		"isTerraformResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func StatusPage_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktn/provider-datadog.statusPage.StatusPage",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (s *jsiiProxy_StatusPage) AddDependsOn(dependency cdktn.ITerraformDependable) {
	if err := s.validateAddDependsOnParameters(dependency); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"addDependsOn",
		[]interface{}{dependency},
	)
}

func (s *jsiiProxy_StatusPage) AddMoveTarget(moveTarget *string) {
	if err := s.validateAddMoveTargetParameters(moveTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"addMoveTarget",
		[]interface{}{moveTarget},
	)
}

func (s *jsiiProxy_StatusPage) AddOverride(path *string, value interface{}) {
	if err := s.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (s *jsiiProxy_StatusPage) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := s.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		s,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StatusPage) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := s.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		s,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StatusPage) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := s.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		s,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StatusPage) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := s.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		s,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StatusPage) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := s.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		s,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StatusPage) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := s.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		s,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StatusPage) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := s.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		s,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StatusPage) GetStringAttribute(terraformAttribute *string) *string {
	if err := s.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		s,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StatusPage) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := s.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		s,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StatusPage) HasResourceMove() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		s,
		"hasResourceMove",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StatusPage) ImportFrom(id *string, provider cdktn.TerraformProvider) {
	if err := s.validateImportFromParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"importFrom",
		[]interface{}{id, provider},
	)
}

func (s *jsiiProxy_StatusPage) InstanceFqn(key interface{}) *string {
	if err := s.validateInstanceFqnParameters(key); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		s,
		"instanceFqn",
		[]interface{}{key},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StatusPage) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := s.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		s,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StatusPage) MarkWriteOnlyAttribute(value interface{}) interface{} {
	if err := s.validateMarkWriteOnlyAttributeParameters(value); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		s,
		"markWriteOnlyAttribute",
		[]interface{}{value},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StatusPage) MoveFromId(id *string) {
	if err := s.validateMoveFromIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"moveFromId",
		[]interface{}{id},
	)
}

func (s *jsiiProxy_StatusPage) MoveTo(moveTarget *string, index interface{}) {
	if err := s.validateMoveToParameters(moveTarget, index); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"moveTo",
		[]interface{}{moveTarget, index},
	)
}

func (s *jsiiProxy_StatusPage) MoveToId(id *string) {
	if err := s.validateMoveToIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"moveToId",
		[]interface{}{id},
	)
}

func (s *jsiiProxy_StatusPage) OverrideLogicalId(newLogicalId *string) {
	if err := s.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (s *jsiiProxy_StatusPage) RegisterProviderFeatureUsage(feature cdktn.ProviderFeature) {
	if err := s.validateRegisterProviderFeatureUsageParameters(feature); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"registerProviderFeatureUsage",
		[]interface{}{feature},
	)
}

func (s *jsiiProxy_StatusPage) ResetCompanyLogo() {
	_jsii_.InvokeVoid(
		s,
		"resetCompanyLogo",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StatusPage) ResetEmailHeaderImage() {
	_jsii_.InvokeVoid(
		s,
		"resetEmailHeaderImage",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StatusPage) ResetEmailNotificationsEnabled() {
	_jsii_.InvokeVoid(
		s,
		"resetEmailNotificationsEnabled",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StatusPage) ResetFavicon() {
	_jsii_.InvokeVoid(
		s,
		"resetFavicon",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StatusPage) ResetMsTeamsSubscriptionsEnabled() {
	_jsii_.InvokeVoid(
		s,
		"resetMsTeamsSubscriptionsEnabled",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StatusPage) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		s,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StatusPage) ResetRssFeedEnabled() {
	_jsii_.InvokeVoid(
		s,
		"resetRssFeedEnabled",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StatusPage) ResetSlackAppIcon() {
	_jsii_.InvokeVoid(
		s,
		"resetSlackAppIcon",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StatusPage) ResetSlackSubscriptionsEnabled() {
	_jsii_.InvokeVoid(
		s,
		"resetSlackSubscriptionsEnabled",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StatusPage) ResetSubscriptionsEnabled() {
	_jsii_.InvokeVoid(
		s,
		"resetSubscriptionsEnabled",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StatusPage) ResetVisualizationLayout() {
	_jsii_.InvokeVoid(
		s,
		"resetVisualizationLayout",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StatusPage) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		s,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StatusPage) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		s,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StatusPage) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		s,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StatusPage) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		s,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StatusPage) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		s,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StatusPage) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		s,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StatusPage) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		s,
		"with",
		args,
		&returns,
	)

	return returns
}

