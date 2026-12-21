// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package referencetable

// Building without runtime type checking enabled, so all the below just return nil

func (r *jsiiProxy_ReferenceTable) validateAddDependsOnParameters(dependency cdktn.ITerraformDependable) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validateAddMoveTargetParameters(moveTarget *string) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validateAddOverrideParameters(path *string, value interface{}) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validateGetAnyMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validateGetBooleanAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validateGetBooleanMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validateGetListAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validateGetNumberAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validateGetNumberListAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validateGetNumberMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validateGetStringAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validateGetStringMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validateImportFromParameters(id *string) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validateInstanceFqnParameters(key interface{}) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validateInterpolationForAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validateMarkWriteOnlyAttributeParameters(value interface{}) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validateMoveFromIdParameters(id *string) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validateMoveToParameters(moveTarget *string, index interface{}) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validateMoveToIdParameters(id *string) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validateOverrideLogicalIdParameters(newLogicalId *string) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validatePutFileMetadataParameters(value *ReferenceTableFileMetadata) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validatePutSchemaParameters(value *ReferenceTableSchema) error {
	return nil
}

func (r *jsiiProxy_ReferenceTable) validateRegisterProviderFeatureUsageParameters(feature cdktn.ProviderFeature) error {
	return nil
}

func validateReferenceTable_GenerateConfigForImportParameters(scope constructs.Construct, importToId *string, importFromId *string) error {
	return nil
}

func validateReferenceTable_IsConstructParameters(x interface{}) error {
	return nil
}

func validateReferenceTable_IsTerraformElementParameters(x interface{}) error {
	return nil
}

func validateReferenceTable_IsTerraformResourceParameters(x interface{}) error {
	return nil
}

func (j *jsiiProxy_ReferenceTable) validateSetAdditionalPropertiesParameters(val *map[string]*string) error {
	return nil
}

func (j *jsiiProxy_ReferenceTable) validateSetConnectionParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_ReferenceTable) validateSetCountParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_ReferenceTable) validateSetDescriptionParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_ReferenceTable) validateSetLifecycleParameters(val *cdktn.TerraformResourceLifecycle) error {
	return nil
}

func (j *jsiiProxy_ReferenceTable) validateSetProvisionersParameters(val *[]interface{}) error {
	return nil
}

func (j *jsiiProxy_ReferenceTable) validateSetSourceParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_ReferenceTable) validateSetTableNameParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_ReferenceTable) validateSetTagsParameters(val *[]*string) error {
	return nil
}

func validateNewReferenceTableParameters(scope constructs.Construct, id *string, config *ReferenceTableConfig) error {
	return nil
}

