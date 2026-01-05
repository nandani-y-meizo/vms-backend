package types

var AllowedMasterFields = map[string][]string{
	"region": {
		"region_code",
		"region_name",
	},
	"branch": {
		"branch_code",
		"branch_name",
		"region_code",
	},
	"department": {
		"department_code",
		"department_name",
	},
	"designation": {
		"designation_code",
		"designation_name",
	},
	"grade": {
		"grade_code",
		"grade_name",
	},
	"employee_category": {
		"category_code",
		"category_name",
	},
	"project": {
		"project_code",
		"project_name",
	},
	"state": {
		"state_code",
		"state_name",
	},
	"city": {
		"city_code",
		"city_name",
		"state_code",
	},
	"employee": {
		"employee_code",
		"attendance_code",
		"title",
		"first_name",
		"middle_name",
		"last_name",
		"gender",
		"marital_status",
		"pan_number",
		"aadhar_number",
		"official_email",
		"personal_email",
		"blood_group",
		"birth_date",
		"birth_place",
		"religion",
		"caste",
		"emergency_contact_number",
		"relationship",
		"nationality",
		"status",
	},
}
