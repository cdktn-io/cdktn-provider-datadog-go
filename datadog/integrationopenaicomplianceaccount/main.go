// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaicomplianceaccount

import (
	"reflect"

	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

func init() {
	_jsii_.RegisterClass(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccount",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccount)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "addDependsOn", GoMethod: "AddDependsOn"},
			_jsii_.MemberMethod{JsiiMethod: "addMoveTarget", GoMethod: "AddMoveTarget"},
			_jsii_.MemberMethod{JsiiMethod: "addOverride", GoMethod: "AddOverride"},
			_jsii_.MemberProperty{JsiiProperty: "authentication", GoGetter: "Authentication"},
			_jsii_.MemberProperty{JsiiProperty: "authenticationInput", GoGetter: "AuthenticationInput"},
			_jsii_.MemberProperty{JsiiProperty: "cdktfStack", GoGetter: "CdktfStack"},
			_jsii_.MemberProperty{JsiiProperty: "connection", GoGetter: "Connection"},
			_jsii_.MemberProperty{JsiiProperty: "constructNodeMetadata", GoGetter: "ConstructNodeMetadata"},
			_jsii_.MemberProperty{JsiiProperty: "count", GoGetter: "Count"},
			_jsii_.MemberProperty{JsiiProperty: "dataflows", GoGetter: "Dataflows"},
			_jsii_.MemberProperty{JsiiProperty: "dataflowsInput", GoGetter: "DataflowsInput"},
			_jsii_.MemberProperty{JsiiProperty: "dependsOn", GoGetter: "DependsOn"},
			_jsii_.MemberProperty{JsiiProperty: "forEach", GoGetter: "ForEach"},
			_jsii_.MemberProperty{JsiiProperty: "fqn", GoGetter: "Fqn"},
			_jsii_.MemberProperty{JsiiProperty: "friendlyUniqueId", GoGetter: "FriendlyUniqueId"},
			_jsii_.MemberMethod{JsiiMethod: "getAnyMapAttribute", GoMethod: "GetAnyMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getBooleanAttribute", GoMethod: "GetBooleanAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getBooleanMapAttribute", GoMethod: "GetBooleanMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getListAttribute", GoMethod: "GetListAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getNumberAttribute", GoMethod: "GetNumberAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getNumberListAttribute", GoMethod: "GetNumberListAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getNumberMapAttribute", GoMethod: "GetNumberMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getStringAttribute", GoMethod: "GetStringAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getStringMapAttribute", GoMethod: "GetStringMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "hasResourceMove", GoMethod: "HasResourceMove"},
			_jsii_.MemberProperty{JsiiProperty: "id", GoGetter: "Id"},
			_jsii_.MemberMethod{JsiiMethod: "importFrom", GoMethod: "ImportFrom"},
			_jsii_.MemberMethod{JsiiMethod: "instanceFqn", GoMethod: "InstanceFqn"},
			_jsii_.MemberMethod{JsiiMethod: "interpolationForAttribute", GoMethod: "InterpolationForAttribute"},
			_jsii_.MemberProperty{JsiiProperty: "lifecycle", GoGetter: "Lifecycle"},
			_jsii_.MemberMethod{JsiiMethod: "markWriteOnlyAttribute", GoMethod: "MarkWriteOnlyAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "moveFromId", GoMethod: "MoveFromId"},
			_jsii_.MemberMethod{JsiiMethod: "moveTo", GoMethod: "MoveTo"},
			_jsii_.MemberMethod{JsiiMethod: "moveToId", GoMethod: "MoveToId"},
			_jsii_.MemberProperty{JsiiProperty: "name", GoGetter: "Name"},
			_jsii_.MemberProperty{JsiiProperty: "nameInput", GoGetter: "NameInput"},
			_jsii_.MemberProperty{JsiiProperty: "node", GoGetter: "Node"},
			_jsii_.MemberMethod{JsiiMethod: "overrideLogicalId", GoMethod: "OverrideLogicalId"},
			_jsii_.MemberProperty{JsiiProperty: "provider", GoGetter: "Provider"},
			_jsii_.MemberProperty{JsiiProperty: "provisioners", GoGetter: "Provisioners"},
			_jsii_.MemberMethod{JsiiMethod: "putAuthentication", GoMethod: "PutAuthentication"},
			_jsii_.MemberMethod{JsiiMethod: "putDataflows", GoMethod: "PutDataflows"},
			_jsii_.MemberMethod{JsiiMethod: "putSettings", GoMethod: "PutSettings"},
			_jsii_.MemberProperty{JsiiProperty: "rawOverrides", GoGetter: "RawOverrides"},
			_jsii_.MemberMethod{JsiiMethod: "registerProviderFeatureUsage", GoMethod: "RegisterProviderFeatureUsage"},
			_jsii_.MemberMethod{JsiiMethod: "resetDataflows", GoMethod: "ResetDataflows"},
			_jsii_.MemberMethod{JsiiMethod: "resetOverrideLogicalId", GoMethod: "ResetOverrideLogicalId"},
			_jsii_.MemberProperty{JsiiProperty: "settings", GoGetter: "Settings"},
			_jsii_.MemberProperty{JsiiProperty: "settingsInput", GoGetter: "SettingsInput"},
			_jsii_.MemberMethod{JsiiMethod: "synthesizeAttributes", GoMethod: "SynthesizeAttributes"},
			_jsii_.MemberMethod{JsiiMethod: "synthesizeHclAttributes", GoMethod: "SynthesizeHclAttributes"},
			_jsii_.MemberProperty{JsiiProperty: "terraformGeneratorMetadata", GoGetter: "TerraformGeneratorMetadata"},
			_jsii_.MemberProperty{JsiiProperty: "terraformMetaArguments", GoGetter: "TerraformMetaArguments"},
			_jsii_.MemberProperty{JsiiProperty: "terraformResourceType", GoGetter: "TerraformResourceType"},
			_jsii_.MemberMethod{JsiiMethod: "toHclTerraform", GoMethod: "ToHclTerraform"},
			_jsii_.MemberMethod{JsiiMethod: "toMetadata", GoMethod: "ToMetadata"},
			_jsii_.MemberMethod{JsiiMethod: "toString", GoMethod: "ToString"},
			_jsii_.MemberMethod{JsiiMethod: "toTerraform", GoMethod: "ToTerraform"},
			_jsii_.MemberMethod{JsiiMethod: "with", GoMethod: "With"},
		},
		func() interface{} {
			j := jsiiProxy_IntegrationOpenaiComplianceAccount{}
			_jsii_.InitJsiiProxy(&j.Type__cdktnTerraformResource)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountAuthentication",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountAuthentication)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountAuthenticationOpenAiComplianceIntegrationAccountBearerTokenAuth",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountAuthenticationOpenAiComplianceIntegrationAccountBearerTokenAuth)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountAuthenticationOpenAiComplianceIntegrationAccountBearerTokenAuthOutputReference",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountAuthenticationOpenAiComplianceIntegrationAccountBearerTokenAuthOutputReference)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberProperty{JsiiProperty: "authType", GoGetter: "AuthType"},
			_jsii_.MemberProperty{JsiiProperty: "authTypeInput", GoGetter: "AuthTypeInput"},
			_jsii_.MemberProperty{JsiiProperty: "complexObjectIndex", GoGetter: "ComplexObjectIndex"},
			_jsii_.MemberProperty{JsiiProperty: "complexObjectIsFromSet", GoGetter: "ComplexObjectIsFromSet"},
			_jsii_.MemberMethod{JsiiMethod: "computeFqn", GoMethod: "ComputeFqn"},
			_jsii_.MemberProperty{JsiiProperty: "creationStack", GoGetter: "CreationStack"},
			_jsii_.MemberProperty{JsiiProperty: "fqn", GoGetter: "Fqn"},
			_jsii_.MemberMethod{JsiiMethod: "getAnyMapAttribute", GoMethod: "GetAnyMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getBooleanAttribute", GoMethod: "GetBooleanAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getBooleanMapAttribute", GoMethod: "GetBooleanMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getListAttribute", GoMethod: "GetListAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getNumberAttribute", GoMethod: "GetNumberAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getNumberListAttribute", GoMethod: "GetNumberListAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getNumberMapAttribute", GoMethod: "GetNumberMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getStringAttribute", GoMethod: "GetStringAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getStringMapAttribute", GoMethod: "GetStringMapAttribute"},
			_jsii_.MemberProperty{JsiiProperty: "internalValue", GoGetter: "InternalValue"},
			_jsii_.MemberMethod{JsiiMethod: "interpolationAsList", GoMethod: "InterpolationAsList"},
			_jsii_.MemberMethod{JsiiMethod: "interpolationForAttribute", GoMethod: "InterpolationForAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "resetAuthType", GoMethod: "ResetAuthType"},
			_jsii_.MemberMethod{JsiiMethod: "resetToken", GoMethod: "ResetToken"},
			_jsii_.MemberMethod{JsiiMethod: "resetTokenWo", GoMethod: "ResetTokenWo"},
			_jsii_.MemberMethod{JsiiMethod: "resetTokenWoVersion", GoMethod: "ResetTokenWoVersion"},
			_jsii_.MemberMethod{JsiiMethod: "resolve", GoMethod: "Resolve"},
			_jsii_.MemberProperty{JsiiProperty: "terraformAttribute", GoGetter: "TerraformAttribute"},
			_jsii_.MemberProperty{JsiiProperty: "terraformResource", GoGetter: "TerraformResource"},
			_jsii_.MemberProperty{JsiiProperty: "token", GoGetter: "Token"},
			_jsii_.MemberProperty{JsiiProperty: "tokenInput", GoGetter: "TokenInput"},
			_jsii_.MemberProperty{JsiiProperty: "tokenWo", GoGetter: "TokenWo"},
			_jsii_.MemberProperty{JsiiProperty: "tokenWoInput", GoGetter: "TokenWoInput"},
			_jsii_.MemberProperty{JsiiProperty: "tokenWoVersion", GoGetter: "TokenWoVersion"},
			_jsii_.MemberProperty{JsiiProperty: "tokenWoVersionInput", GoGetter: "TokenWoVersionInput"},
			_jsii_.MemberMethod{JsiiMethod: "toString", GoMethod: "ToString"},
		},
		func() interface{} {
			j := jsiiProxy_IntegrationOpenaiComplianceAccountAuthenticationOpenAiComplianceIntegrationAccountBearerTokenAuthOutputReference{}
			_jsii_.InitJsiiProxy(&j.Type__cdktnComplexObject)
			return &j
		},
	)
	_jsii_.RegisterClass(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountAuthenticationOutputReference",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountAuthenticationOutputReference)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberProperty{JsiiProperty: "complexObjectIndex", GoGetter: "ComplexObjectIndex"},
			_jsii_.MemberProperty{JsiiProperty: "complexObjectIsFromSet", GoGetter: "ComplexObjectIsFromSet"},
			_jsii_.MemberMethod{JsiiMethod: "computeFqn", GoMethod: "ComputeFqn"},
			_jsii_.MemberProperty{JsiiProperty: "creationStack", GoGetter: "CreationStack"},
			_jsii_.MemberProperty{JsiiProperty: "fqn", GoGetter: "Fqn"},
			_jsii_.MemberMethod{JsiiMethod: "getAnyMapAttribute", GoMethod: "GetAnyMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getBooleanAttribute", GoMethod: "GetBooleanAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getBooleanMapAttribute", GoMethod: "GetBooleanMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getListAttribute", GoMethod: "GetListAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getNumberAttribute", GoMethod: "GetNumberAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getNumberListAttribute", GoMethod: "GetNumberListAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getNumberMapAttribute", GoMethod: "GetNumberMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getStringAttribute", GoMethod: "GetStringAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getStringMapAttribute", GoMethod: "GetStringMapAttribute"},
			_jsii_.MemberProperty{JsiiProperty: "internalValue", GoGetter: "InternalValue"},
			_jsii_.MemberMethod{JsiiMethod: "interpolationAsList", GoMethod: "InterpolationAsList"},
			_jsii_.MemberMethod{JsiiMethod: "interpolationForAttribute", GoMethod: "InterpolationForAttribute"},
			_jsii_.MemberProperty{JsiiProperty: "openAiComplianceIntegrationAccountBearerTokenAuth", GoGetter: "OpenAiComplianceIntegrationAccountBearerTokenAuth"},
			_jsii_.MemberProperty{JsiiProperty: "openAiComplianceIntegrationAccountBearerTokenAuthInput", GoGetter: "OpenAiComplianceIntegrationAccountBearerTokenAuthInput"},
			_jsii_.MemberMethod{JsiiMethod: "putOpenAiComplianceIntegrationAccountBearerTokenAuth", GoMethod: "PutOpenAiComplianceIntegrationAccountBearerTokenAuth"},
			_jsii_.MemberMethod{JsiiMethod: "resetOpenAiComplianceIntegrationAccountBearerTokenAuth", GoMethod: "ResetOpenAiComplianceIntegrationAccountBearerTokenAuth"},
			_jsii_.MemberMethod{JsiiMethod: "resolve", GoMethod: "Resolve"},
			_jsii_.MemberProperty{JsiiProperty: "terraformAttribute", GoGetter: "TerraformAttribute"},
			_jsii_.MemberProperty{JsiiProperty: "terraformResource", GoGetter: "TerraformResource"},
			_jsii_.MemberMethod{JsiiMethod: "toString", GoMethod: "ToString"},
		},
		func() interface{} {
			j := jsiiProxy_IntegrationOpenaiComplianceAccountAuthenticationOutputReference{}
			_jsii_.InitJsiiProxy(&j.Type__cdktnComplexObject)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountConfig",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountConfig)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflows",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountDataflows)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAgentConsole",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAgentConsole)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAgentConsoleStatus",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAgentConsoleStatus)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppAuthLogs",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppAuthLogs)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppAuthLogsStatus",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppAuthLogsStatus)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogs",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogs)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberProperty{JsiiProperty: "complexObjectIndex", GoGetter: "ComplexObjectIndex"},
			_jsii_.MemberProperty{JsiiProperty: "complexObjectIsFromSet", GoGetter: "ComplexObjectIsFromSet"},
			_jsii_.MemberMethod{JsiiMethod: "computeFqn", GoMethod: "ComputeFqn"},
			_jsii_.MemberProperty{JsiiProperty: "creationStack", GoGetter: "CreationStack"},
			_jsii_.MemberProperty{JsiiProperty: "enabled", GoGetter: "Enabled"},
			_jsii_.MemberProperty{JsiiProperty: "enabledInput", GoGetter: "EnabledInput"},
			_jsii_.MemberProperty{JsiiProperty: "fqn", GoGetter: "Fqn"},
			_jsii_.MemberMethod{JsiiMethod: "getAnyMapAttribute", GoMethod: "GetAnyMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getBooleanAttribute", GoMethod: "GetBooleanAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getBooleanMapAttribute", GoMethod: "GetBooleanMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getListAttribute", GoMethod: "GetListAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getNumberAttribute", GoMethod: "GetNumberAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getNumberListAttribute", GoMethod: "GetNumberListAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getNumberMapAttribute", GoMethod: "GetNumberMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getStringAttribute", GoMethod: "GetStringAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getStringMapAttribute", GoMethod: "GetStringMapAttribute"},
			_jsii_.MemberProperty{JsiiProperty: "internalValue", GoGetter: "InternalValue"},
			_jsii_.MemberMethod{JsiiMethod: "interpolationAsList", GoMethod: "InterpolationAsList"},
			_jsii_.MemberMethod{JsiiMethod: "interpolationForAttribute", GoMethod: "InterpolationForAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "resolve", GoMethod: "Resolve"},
			_jsii_.MemberProperty{JsiiProperty: "status", GoGetter: "Status"},
			_jsii_.MemberProperty{JsiiProperty: "terraformAttribute", GoGetter: "TerraformAttribute"},
			_jsii_.MemberProperty{JsiiProperty: "terraformResource", GoGetter: "TerraformResource"},
			_jsii_.MemberMethod{JsiiMethod: "toString", GoMethod: "ToString"},
		},
		func() interface{} {
			j := jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsOutputReference{}
			_jsii_.InitJsiiProxy(&j.Type__cdktnComplexObject)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsStatus",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsStatus)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsStatusOutputReference",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsStatusOutputReference)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberProperty{JsiiProperty: "complexObjectIndex", GoGetter: "ComplexObjectIndex"},
			_jsii_.MemberProperty{JsiiProperty: "complexObjectIsFromSet", GoGetter: "ComplexObjectIsFromSet"},
			_jsii_.MemberMethod{JsiiMethod: "computeFqn", GoMethod: "ComputeFqn"},
			_jsii_.MemberProperty{JsiiProperty: "creationStack", GoGetter: "CreationStack"},
			_jsii_.MemberProperty{JsiiProperty: "fqn", GoGetter: "Fqn"},
			_jsii_.MemberMethod{JsiiMethod: "getAnyMapAttribute", GoMethod: "GetAnyMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getBooleanAttribute", GoMethod: "GetBooleanAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getBooleanMapAttribute", GoMethod: "GetBooleanMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getListAttribute", GoMethod: "GetListAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getNumberAttribute", GoMethod: "GetNumberAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getNumberListAttribute", GoMethod: "GetNumberListAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getNumberMapAttribute", GoMethod: "GetNumberMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getStringAttribute", GoMethod: "GetStringAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getStringMapAttribute", GoMethod: "GetStringMapAttribute"},
			_jsii_.MemberProperty{JsiiProperty: "health", GoGetter: "Health"},
			_jsii_.MemberProperty{JsiiProperty: "internalValue", GoGetter: "InternalValue"},
			_jsii_.MemberMethod{JsiiMethod: "interpolationAsList", GoMethod: "InterpolationAsList"},
			_jsii_.MemberMethod{JsiiMethod: "interpolationForAttribute", GoMethod: "InterpolationForAttribute"},
			_jsii_.MemberProperty{JsiiProperty: "message", GoGetter: "Message"},
			_jsii_.MemberMethod{JsiiMethod: "resolve", GoMethod: "Resolve"},
			_jsii_.MemberProperty{JsiiProperty: "terraformAttribute", GoGetter: "TerraformAttribute"},
			_jsii_.MemberProperty{JsiiProperty: "terraformResource", GoGetter: "TerraformResource"},
			_jsii_.MemberMethod{JsiiMethod: "toString", GoMethod: "ToString"},
			_jsii_.MemberProperty{JsiiProperty: "updatedAt", GoGetter: "UpdatedAt"},
		},
		func() interface{} {
			j := jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogsStatusOutputReference{}
			_jsii_.InitJsiiProxy(&j.Type__cdktnComplexObject)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAuditLogs",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAuditLogs)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAuditLogsStatus",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAuditLogsStatus)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAuthLogs",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAuthLogs)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAuthLogsStatus",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAuthLogsStatus)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceCodexLogs",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceCodexLogs)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceCodexLogsStatus",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceCodexLogsStatus)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceCodexSecurityLogs",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceCodexSecurityLogs)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceCodexSecurityLogsStatus",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceCodexSecurityLogsStatus)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceConversationMessages",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceConversationMessages)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceConversationMessagesStatus",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceConversationMessagesStatus)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountDataflowsOutputReference",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountDataflowsOutputReference)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberProperty{JsiiProperty: "complexObjectIndex", GoGetter: "ComplexObjectIndex"},
			_jsii_.MemberProperty{JsiiProperty: "complexObjectIsFromSet", GoGetter: "ComplexObjectIsFromSet"},
			_jsii_.MemberMethod{JsiiMethod: "computeFqn", GoMethod: "ComputeFqn"},
			_jsii_.MemberProperty{JsiiProperty: "creationStack", GoGetter: "CreationStack"},
			_jsii_.MemberProperty{JsiiProperty: "fqn", GoGetter: "Fqn"},
			_jsii_.MemberMethod{JsiiMethod: "getAnyMapAttribute", GoMethod: "GetAnyMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getBooleanAttribute", GoMethod: "GetBooleanAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getBooleanMapAttribute", GoMethod: "GetBooleanMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getListAttribute", GoMethod: "GetListAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getNumberAttribute", GoMethod: "GetNumberAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getNumberListAttribute", GoMethod: "GetNumberListAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getNumberMapAttribute", GoMethod: "GetNumberMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getStringAttribute", GoMethod: "GetStringAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getStringMapAttribute", GoMethod: "GetStringMapAttribute"},
			_jsii_.MemberProperty{JsiiProperty: "internalValue", GoGetter: "InternalValue"},
			_jsii_.MemberMethod{JsiiMethod: "interpolationAsList", GoMethod: "InterpolationAsList"},
			_jsii_.MemberMethod{JsiiMethod: "interpolationForAttribute", GoMethod: "InterpolationForAttribute"},
			_jsii_.MemberProperty{JsiiProperty: "openaiComplianceAgentConsole", GoGetter: "OpenaiComplianceAgentConsole"},
			_jsii_.MemberProperty{JsiiProperty: "openaiComplianceAgentConsoleInput", GoGetter: "OpenaiComplianceAgentConsoleInput"},
			_jsii_.MemberProperty{JsiiProperty: "openaiComplianceAppAuthLogs", GoGetter: "OpenaiComplianceAppAuthLogs"},
			_jsii_.MemberProperty{JsiiProperty: "openaiComplianceAppAuthLogsInput", GoGetter: "OpenaiComplianceAppAuthLogsInput"},
			_jsii_.MemberProperty{JsiiProperty: "openaiComplianceAppLogs", GoGetter: "OpenaiComplianceAppLogs"},
			_jsii_.MemberProperty{JsiiProperty: "openaiComplianceAppLogsInput", GoGetter: "OpenaiComplianceAppLogsInput"},
			_jsii_.MemberProperty{JsiiProperty: "openaiComplianceAuditLogs", GoGetter: "OpenaiComplianceAuditLogs"},
			_jsii_.MemberProperty{JsiiProperty: "openaiComplianceAuditLogsInput", GoGetter: "OpenaiComplianceAuditLogsInput"},
			_jsii_.MemberProperty{JsiiProperty: "openaiComplianceAuthLogs", GoGetter: "OpenaiComplianceAuthLogs"},
			_jsii_.MemberProperty{JsiiProperty: "openaiComplianceAuthLogsInput", GoGetter: "OpenaiComplianceAuthLogsInput"},
			_jsii_.MemberProperty{JsiiProperty: "openaiComplianceCodexLogs", GoGetter: "OpenaiComplianceCodexLogs"},
			_jsii_.MemberProperty{JsiiProperty: "openaiComplianceCodexLogsInput", GoGetter: "OpenaiComplianceCodexLogsInput"},
			_jsii_.MemberProperty{JsiiProperty: "openaiComplianceCodexSecurityLogs", GoGetter: "OpenaiComplianceCodexSecurityLogs"},
			_jsii_.MemberProperty{JsiiProperty: "openaiComplianceCodexSecurityLogsInput", GoGetter: "OpenaiComplianceCodexSecurityLogsInput"},
			_jsii_.MemberProperty{JsiiProperty: "openaiComplianceConversationMessages", GoGetter: "OpenaiComplianceConversationMessages"},
			_jsii_.MemberProperty{JsiiProperty: "openaiComplianceConversationMessagesInput", GoGetter: "OpenaiComplianceConversationMessagesInput"},
			_jsii_.MemberMethod{JsiiMethod: "putOpenaiComplianceAgentConsole", GoMethod: "PutOpenaiComplianceAgentConsole"},
			_jsii_.MemberMethod{JsiiMethod: "putOpenaiComplianceAppAuthLogs", GoMethod: "PutOpenaiComplianceAppAuthLogs"},
			_jsii_.MemberMethod{JsiiMethod: "putOpenaiComplianceAppLogs", GoMethod: "PutOpenaiComplianceAppLogs"},
			_jsii_.MemberMethod{JsiiMethod: "putOpenaiComplianceAuditLogs", GoMethod: "PutOpenaiComplianceAuditLogs"},
			_jsii_.MemberMethod{JsiiMethod: "putOpenaiComplianceAuthLogs", GoMethod: "PutOpenaiComplianceAuthLogs"},
			_jsii_.MemberMethod{JsiiMethod: "putOpenaiComplianceCodexLogs", GoMethod: "PutOpenaiComplianceCodexLogs"},
			_jsii_.MemberMethod{JsiiMethod: "putOpenaiComplianceCodexSecurityLogs", GoMethod: "PutOpenaiComplianceCodexSecurityLogs"},
			_jsii_.MemberMethod{JsiiMethod: "putOpenaiComplianceConversationMessages", GoMethod: "PutOpenaiComplianceConversationMessages"},
			_jsii_.MemberMethod{JsiiMethod: "resetOpenaiComplianceAgentConsole", GoMethod: "ResetOpenaiComplianceAgentConsole"},
			_jsii_.MemberMethod{JsiiMethod: "resetOpenaiComplianceAppAuthLogs", GoMethod: "ResetOpenaiComplianceAppAuthLogs"},
			_jsii_.MemberMethod{JsiiMethod: "resetOpenaiComplianceAppLogs", GoMethod: "ResetOpenaiComplianceAppLogs"},
			_jsii_.MemberMethod{JsiiMethod: "resetOpenaiComplianceAuditLogs", GoMethod: "ResetOpenaiComplianceAuditLogs"},
			_jsii_.MemberMethod{JsiiMethod: "resetOpenaiComplianceAuthLogs", GoMethod: "ResetOpenaiComplianceAuthLogs"},
			_jsii_.MemberMethod{JsiiMethod: "resetOpenaiComplianceCodexLogs", GoMethod: "ResetOpenaiComplianceCodexLogs"},
			_jsii_.MemberMethod{JsiiMethod: "resetOpenaiComplianceCodexSecurityLogs", GoMethod: "ResetOpenaiComplianceCodexSecurityLogs"},
			_jsii_.MemberMethod{JsiiMethod: "resetOpenaiComplianceConversationMessages", GoMethod: "ResetOpenaiComplianceConversationMessages"},
			_jsii_.MemberMethod{JsiiMethod: "resolve", GoMethod: "Resolve"},
			_jsii_.MemberProperty{JsiiProperty: "terraformAttribute", GoGetter: "TerraformAttribute"},
			_jsii_.MemberProperty{JsiiProperty: "terraformResource", GoGetter: "TerraformResource"},
			_jsii_.MemberMethod{JsiiMethod: "toString", GoMethod: "ToString"},
		},
		func() interface{} {
			j := jsiiProxy_IntegrationOpenaiComplianceAccountDataflowsOutputReference{}
			_jsii_.InitJsiiProxy(&j.Type__cdktnComplexObject)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountSettings",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountSettings)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@cdktn/provider-datadog.integrationOpenaiComplianceAccount.IntegrationOpenaiComplianceAccountSettingsOutputReference",
		reflect.TypeOf((*IntegrationOpenaiComplianceAccountSettingsOutputReference)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberProperty{JsiiProperty: "complexObjectIndex", GoGetter: "ComplexObjectIndex"},
			_jsii_.MemberProperty{JsiiProperty: "complexObjectIsFromSet", GoGetter: "ComplexObjectIsFromSet"},
			_jsii_.MemberMethod{JsiiMethod: "computeFqn", GoMethod: "ComputeFqn"},
			_jsii_.MemberProperty{JsiiProperty: "creationStack", GoGetter: "CreationStack"},
			_jsii_.MemberProperty{JsiiProperty: "fqn", GoGetter: "Fqn"},
			_jsii_.MemberMethod{JsiiMethod: "getAnyMapAttribute", GoMethod: "GetAnyMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getBooleanAttribute", GoMethod: "GetBooleanAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getBooleanMapAttribute", GoMethod: "GetBooleanMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getListAttribute", GoMethod: "GetListAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getNumberAttribute", GoMethod: "GetNumberAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getNumberListAttribute", GoMethod: "GetNumberListAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getNumberMapAttribute", GoMethod: "GetNumberMapAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getStringAttribute", GoMethod: "GetStringAttribute"},
			_jsii_.MemberMethod{JsiiMethod: "getStringMapAttribute", GoMethod: "GetStringMapAttribute"},
			_jsii_.MemberProperty{JsiiProperty: "internalValue", GoGetter: "InternalValue"},
			_jsii_.MemberMethod{JsiiMethod: "interpolationAsList", GoMethod: "InterpolationAsList"},
			_jsii_.MemberMethod{JsiiMethod: "interpolationForAttribute", GoMethod: "InterpolationForAttribute"},
			_jsii_.MemberProperty{JsiiProperty: "openaiComplianceWorkspaceId", GoGetter: "OpenaiComplianceWorkspaceId"},
			_jsii_.MemberProperty{JsiiProperty: "openaiComplianceWorkspaceIdInput", GoGetter: "OpenaiComplianceWorkspaceIdInput"},
			_jsii_.MemberMethod{JsiiMethod: "resolve", GoMethod: "Resolve"},
			_jsii_.MemberProperty{JsiiProperty: "terraformAttribute", GoGetter: "TerraformAttribute"},
			_jsii_.MemberProperty{JsiiProperty: "terraformResource", GoGetter: "TerraformResource"},
			_jsii_.MemberMethod{JsiiMethod: "toString", GoMethod: "ToString"},
		},
		func() interface{} {
			j := jsiiProxy_IntegrationOpenaiComplianceAccountSettingsOutputReference{}
			_jsii_.InitJsiiProxy(&j.Type__cdktnComplexObject)
			return &j
		},
	)
}
