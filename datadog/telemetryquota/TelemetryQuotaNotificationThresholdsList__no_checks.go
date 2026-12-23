// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package telemetryquota

// Building without runtime type checking enabled, so all the below just return nil

func (t *jsiiProxy_TelemetryQuotaNotificationThresholdsList) validateAllWithMapKeyParameters(mapKeyAttributeName *string) error {
	return nil
}

func (t *jsiiProxy_TelemetryQuotaNotificationThresholdsList) validateGetParameters(index *float64) error {
	return nil
}

func (t *jsiiProxy_TelemetryQuotaNotificationThresholdsList) validateResolveParameters(context cdktn.IResolveContext) error {
	return nil
}

func (j *jsiiProxy_TelemetryQuotaNotificationThresholdsList) validateSetInternalValueParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_TelemetryQuotaNotificationThresholdsList) validateSetTerraformAttributeParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_TelemetryQuotaNotificationThresholdsList) validateSetTerraformResourceParameters(val cdktn.IInterpolatingParent) error {
	return nil
}

func (j *jsiiProxy_TelemetryQuotaNotificationThresholdsList) validateSetWrapsSetParameters(val *bool) error {
	return nil
}

func validateNewTelemetryQuotaNotificationThresholdsListParameters(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, wrapsSet *bool) error {
	return nil
}

