// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatadogactionconnection

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/datadatadogactionconnection/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

// Represents a {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/data-sources/action_connection datadog_action_connection}.
type DataDatadogActionConnection interface {
	cdktn.TerraformDataSource
	Anthropic() DataDatadogActionConnectionGitlabOutputReference
	Asana() DataDatadogActionConnectionAsanaOutputReference
	Aws() DataDatadogActionConnectionAwsOutputReference
	Azure() DataDatadogActionConnectionAzureOutputReference
	// Experimental.
	CdktfStack() cdktn.TerraformStack
	CircleCi() DataDatadogActionConnectionGitlabOutputReference
	Clickup() DataDatadogActionConnectionGitlabOutputReference
	Cloudflare() DataDatadogActionConnectionCloudflareOutputReference
	ConfigCat() DataDatadogActionConnectionConfigCatOutputReference
	// Experimental.
	ConstructNodeMetadata() *map[string]interface{}
	// Experimental.
	Count() interface{}
	// Experimental.
	SetCount(val interface{})
	Datadog() DataDatadogActionConnectionDatadogOutputReference
	// Experimental.
	DependsOn() *[]*string
	// Experimental.
	SetDependsOn(val *[]*string)
	ExternalSecretsManager() DataDatadogActionConnectionExternalSecretsManagerOutputReference
	Fastly() DataDatadogActionConnectionSplitOutputReference
	// Experimental.
	ForEach() cdktn.ITerraformIterator
	// Experimental.
	SetForEach(val cdktn.ITerraformIterator)
	// Experimental.
	Fqn() *string
	Freshservice() DataDatadogActionConnectionFreshserviceOutputReference
	// Experimental.
	FriendlyUniqueId() *string
	Gcp() DataDatadogActionConnectionGcpOutputReference
	Gemini() DataDatadogActionConnectionSplitOutputReference
	Gitlab() DataDatadogActionConnectionGitlabOutputReference
	GreyNoise() DataDatadogActionConnectionSplitOutputReference
	Http() DataDatadogActionConnectionHttpOutputReference
	HttpInput() interface{}
	Id() *string
	SetId(val *string)
	IdInput() *string
	LaunchDarkly() DataDatadogActionConnectionGitlabOutputReference
	// Experimental.
	Lifecycle() *cdktn.TerraformResourceLifecycle
	// Experimental.
	SetLifecycle(val *cdktn.TerraformResourceLifecycle)
	Name() *string
	// The tree node.
	Node() constructs.Node
	Notion() DataDatadogActionConnectionGitlabOutputReference
	Okta() DataDatadogActionConnectionOktaOutputReference
	Openai() DataDatadogActionConnectionGitlabOutputReference
	// Experimental.
	Provider() cdktn.TerraformProvider
	// Experimental.
	SetProvider(val cdktn.TerraformProvider)
	// Experimental.
	RawOverrides() interface{}
	ServiceNow() DataDatadogActionConnectionServiceNowOutputReference
	Split() DataDatadogActionConnectionSplitOutputReference
	Statsig() DataDatadogActionConnectionSplitOutputReference
	Tags() *[]*string
	// Experimental.
	TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	VirusTotal() DataDatadogActionConnectionSplitOutputReference
	// Adds a dependency on another element, rendered in `depends_on` after the existing entries of `dependsOn`.
	// Experimental.
	AddDependsOn(dependency cdktn.ITerraformDependable)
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
	// Address of one instance of this data source when it was created with `forEach` or `count`, usable wherever an `fqn` is, e.g. to reach an attribute of that instance with `Fn.lookupNested(res.instanceFqn("key"), ["attr"])`, which renders `data.type.id["key"].attr`. `Fn.lookupNested(res.fqn, ["key", "attr"])` would render `data.type.id.key.attr`, which Terraform rejects for `for_each`.
	// Experimental.
	InstanceFqn(key interface{}) *string
	// Experimental.
	InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable
	// Overrides the auto-generated logical ID with a specific ID.
	// Experimental.
	OverrideLogicalId(newLogicalId *string)
	PutHttp(value *DataDatadogActionConnectionHttp)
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
	ResetHttp()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	SynthesizeAttributes() *map[string]interface{}
	SynthesizeHclAttributes() *map[string]interface{}
	// Adds this resource to the terraform JSON output.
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

// The jsii proxy struct for DataDatadogActionConnection
type jsiiProxy_DataDatadogActionConnection struct {
	internal.Type__cdktnTerraformDataSource
}

func (j *jsiiProxy_DataDatadogActionConnection) Anthropic() DataDatadogActionConnectionGitlabOutputReference {
	var returns DataDatadogActionConnectionGitlabOutputReference
	_jsii_.Get(
		j,
		"anthropic",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Asana() DataDatadogActionConnectionAsanaOutputReference {
	var returns DataDatadogActionConnectionAsanaOutputReference
	_jsii_.Get(
		j,
		"asana",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Aws() DataDatadogActionConnectionAwsOutputReference {
	var returns DataDatadogActionConnectionAwsOutputReference
	_jsii_.Get(
		j,
		"aws",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Azure() DataDatadogActionConnectionAzureOutputReference {
	var returns DataDatadogActionConnectionAzureOutputReference
	_jsii_.Get(
		j,
		"azure",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) CdktfStack() cdktn.TerraformStack {
	var returns cdktn.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) CircleCi() DataDatadogActionConnectionGitlabOutputReference {
	var returns DataDatadogActionConnectionGitlabOutputReference
	_jsii_.Get(
		j,
		"circleCi",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Clickup() DataDatadogActionConnectionGitlabOutputReference {
	var returns DataDatadogActionConnectionGitlabOutputReference
	_jsii_.Get(
		j,
		"clickup",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Cloudflare() DataDatadogActionConnectionCloudflareOutputReference {
	var returns DataDatadogActionConnectionCloudflareOutputReference
	_jsii_.Get(
		j,
		"cloudflare",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) ConfigCat() DataDatadogActionConnectionConfigCatOutputReference {
	var returns DataDatadogActionConnectionConfigCatOutputReference
	_jsii_.Get(
		j,
		"configCat",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Datadog() DataDatadogActionConnectionDatadogOutputReference {
	var returns DataDatadogActionConnectionDatadogOutputReference
	_jsii_.Get(
		j,
		"datadog",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) ExternalSecretsManager() DataDatadogActionConnectionExternalSecretsManagerOutputReference {
	var returns DataDatadogActionConnectionExternalSecretsManagerOutputReference
	_jsii_.Get(
		j,
		"externalSecretsManager",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Fastly() DataDatadogActionConnectionSplitOutputReference {
	var returns DataDatadogActionConnectionSplitOutputReference
	_jsii_.Get(
		j,
		"fastly",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) ForEach() cdktn.ITerraformIterator {
	var returns cdktn.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Freshservice() DataDatadogActionConnectionFreshserviceOutputReference {
	var returns DataDatadogActionConnectionFreshserviceOutputReference
	_jsii_.Get(
		j,
		"freshservice",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Gcp() DataDatadogActionConnectionGcpOutputReference {
	var returns DataDatadogActionConnectionGcpOutputReference
	_jsii_.Get(
		j,
		"gcp",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Gemini() DataDatadogActionConnectionSplitOutputReference {
	var returns DataDatadogActionConnectionSplitOutputReference
	_jsii_.Get(
		j,
		"gemini",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Gitlab() DataDatadogActionConnectionGitlabOutputReference {
	var returns DataDatadogActionConnectionGitlabOutputReference
	_jsii_.Get(
		j,
		"gitlab",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) GreyNoise() DataDatadogActionConnectionSplitOutputReference {
	var returns DataDatadogActionConnectionSplitOutputReference
	_jsii_.Get(
		j,
		"greyNoise",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Http() DataDatadogActionConnectionHttpOutputReference {
	var returns DataDatadogActionConnectionHttpOutputReference
	_jsii_.Get(
		j,
		"http",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) HttpInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"httpInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) IdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"idInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) LaunchDarkly() DataDatadogActionConnectionGitlabOutputReference {
	var returns DataDatadogActionConnectionGitlabOutputReference
	_jsii_.Get(
		j,
		"launchDarkly",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Lifecycle() *cdktn.TerraformResourceLifecycle {
	var returns *cdktn.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Notion() DataDatadogActionConnectionGitlabOutputReference {
	var returns DataDatadogActionConnectionGitlabOutputReference
	_jsii_.Get(
		j,
		"notion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Okta() DataDatadogActionConnectionOktaOutputReference {
	var returns DataDatadogActionConnectionOktaOutputReference
	_jsii_.Get(
		j,
		"okta",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Openai() DataDatadogActionConnectionGitlabOutputReference {
	var returns DataDatadogActionConnectionGitlabOutputReference
	_jsii_.Get(
		j,
		"openai",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Provider() cdktn.TerraformProvider {
	var returns cdktn.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) ServiceNow() DataDatadogActionConnectionServiceNowOutputReference {
	var returns DataDatadogActionConnectionServiceNowOutputReference
	_jsii_.Get(
		j,
		"serviceNow",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Split() DataDatadogActionConnectionSplitOutputReference {
	var returns DataDatadogActionConnectionSplitOutputReference
	_jsii_.Get(
		j,
		"split",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Statsig() DataDatadogActionConnectionSplitOutputReference {
	var returns DataDatadogActionConnectionSplitOutputReference
	_jsii_.Get(
		j,
		"statsig",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) Tags() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"tags",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata {
	var returns *cdktn.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatadogActionConnection) VirusTotal() DataDatadogActionConnectionSplitOutputReference {
	var returns DataDatadogActionConnectionSplitOutputReference
	_jsii_.Get(
		j,
		"virusTotal",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/data-sources/action_connection datadog_action_connection} Data Source.
func NewDataDatadogActionConnection(scope constructs.Construct, id *string, config *DataDatadogActionConnectionConfig) DataDatadogActionConnection {
	_init_.Initialize()

	if err := validateNewDataDatadogActionConnectionParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_DataDatadogActionConnection{}

	_jsii_.Create(
		"@cdktn/provider-datadog.dataDatadogActionConnection.DataDatadogActionConnection",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/data-sources/action_connection datadog_action_connection} Data Source.
func NewDataDatadogActionConnection_Override(d DataDatadogActionConnection, scope constructs.Construct, id *string, config *DataDatadogActionConnectionConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.dataDatadogActionConnection.DataDatadogActionConnection",
		[]interface{}{scope, id, config},
		d,
	)
}

func (j *jsiiProxy_DataDatadogActionConnection)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_DataDatadogActionConnection)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_DataDatadogActionConnection)SetForEach(val cdktn.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_DataDatadogActionConnection)SetId(val *string) {
	if err := j.validateSetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"id",
		val,
	)
}

func (j *jsiiProxy_DataDatadogActionConnection)SetLifecycle(val *cdktn.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_DataDatadogActionConnection)SetProvider(val cdktn.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

// Generates CDKTN code for importing a DataDatadogActionConnection resource upon running "cdktn plan <stack-name>".
func DataDatadogActionConnection_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktn.TerraformProvider) cdktn.ImportableResource {
	_init_.Initialize()

	if err := validateDataDatadogActionConnection_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktn.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktn/provider-datadog.dataDatadogActionConnection.DataDatadogActionConnection",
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
func DataDatadogActionConnection_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateDataDatadogActionConnection_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-datadog.dataDatadogActionConnection.DataDatadogActionConnection",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func DataDatadogActionConnection_IsTerraformDataSource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateDataDatadogActionConnection_IsTerraformDataSourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-datadog.dataDatadogActionConnection.DataDatadogActionConnection",
		"isTerraformDataSource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func DataDatadogActionConnection_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateDataDatadogActionConnection_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-datadog.dataDatadogActionConnection.DataDatadogActionConnection",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func DataDatadogActionConnection_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktn/provider-datadog.dataDatadogActionConnection.DataDatadogActionConnection",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (d *jsiiProxy_DataDatadogActionConnection) AddDependsOn(dependency cdktn.ITerraformDependable) {
	if err := d.validateAddDependsOnParameters(dependency); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"addDependsOn",
		[]interface{}{dependency},
	)
}

func (d *jsiiProxy_DataDatadogActionConnection) AddOverride(path *string, value interface{}) {
	if err := d.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (d *jsiiProxy_DataDatadogActionConnection) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (d *jsiiProxy_DataDatadogActionConnection) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DataDatadogActionConnection) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (d *jsiiProxy_DataDatadogActionConnection) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (d *jsiiProxy_DataDatadogActionConnection) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (d *jsiiProxy_DataDatadogActionConnection) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (d *jsiiProxy_DataDatadogActionConnection) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (d *jsiiProxy_DataDatadogActionConnection) GetStringAttribute(terraformAttribute *string) *string {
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

func (d *jsiiProxy_DataDatadogActionConnection) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (d *jsiiProxy_DataDatadogActionConnection) InstanceFqn(key interface{}) *string {
	if err := d.validateInstanceFqnParameters(key); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		d,
		"instanceFqn",
		[]interface{}{key},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatadogActionConnection) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DataDatadogActionConnection) OverrideLogicalId(newLogicalId *string) {
	if err := d.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (d *jsiiProxy_DataDatadogActionConnection) PutHttp(value *DataDatadogActionConnectionHttp) {
	if err := d.validatePutHttpParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putHttp",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatadogActionConnection) RegisterProviderFeatureUsage(feature cdktn.ProviderFeature) {
	if err := d.validateRegisterProviderFeatureUsageParameters(feature); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"registerProviderFeatureUsage",
		[]interface{}{feature},
	)
}

func (d *jsiiProxy_DataDatadogActionConnection) ResetHttp() {
	_jsii_.InvokeVoid(
		d,
		"resetHttp",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatadogActionConnection) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		d,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatadogActionConnection) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		d,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatadogActionConnection) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		d,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatadogActionConnection) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		d,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatadogActionConnection) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		d,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatadogActionConnection) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatadogActionConnection) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		d,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatadogActionConnection) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		d,
		"with",
		args,
		&returns,
	)

	return returns
}

