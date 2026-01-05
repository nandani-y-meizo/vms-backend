package events

import "encoding/json"

type LicenseEvent struct {
	EmployeeCode        string `json:"employee_code"`
	LicenseCode         string `json:"license_code"`
	GroupCode           string `json:"group_code"`
	CompanyCode         string `json:"company_code"`
	ProductCode         string `json:"product_code"`
	CompanyName         string `json:"company_name"`
	ProductName         string `json:"product_name"`
	ContactPerson       string `json:"contact_person"`
	ContactPersonEmail  string `json:"contact_person_email"`
	ContactPersonMobile string `json:"contact_person_mobile"`
}

func NewLicenseEvent() *LicenseEvent {
	return &LicenseEvent{}
}

func (l *LicenseEvent) JSON(payload map[string]interface{}) error {
	b, err := json.Marshal(payload)

	if err != nil {
		return err
	}

	return json.Unmarshal(b, l)
}
