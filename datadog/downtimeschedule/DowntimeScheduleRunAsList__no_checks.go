// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package downtimeschedule

// Building without runtime type checking enabled, so all the below just return nil

func (d *jsiiProxy_DowntimeScheduleRunAsList) validateAllWithMapKeyParameters(mapKeyAttributeName *string) error {
	return nil
}

func (d *jsiiProxy_DowntimeScheduleRunAsList) validateGetParameters(index *float64) error {
	return nil
}

func (d *jsiiProxy_DowntimeScheduleRunAsList) validateResolveParameters(context cdktn.IResolveContext) error {
	return nil
}

func (j *jsiiProxy_DowntimeScheduleRunAsList) validateSetInternalValueParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_DowntimeScheduleRunAsList) validateSetTerraformAttributeParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_DowntimeScheduleRunAsList) validateSetTerraformResourceParameters(val cdktn.IInterpolatingParent) error {
	return nil
}

func (j *jsiiProxy_DowntimeScheduleRunAsList) validateSetWrapsSetParameters(val *bool) error {
	return nil
}

func validateNewDowntimeScheduleRunAsListParameters(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, wrapsSet *bool) error {
	return nil
}

