package requests

import (
	"shared/pkgs/validations"

	"github.com/gin-gonic/gin"
)

type CreateVisitorRequest struct {
	FirstName      string `json:"first_name" form:"first_name" binding:"required"`
	LastName       string `json:"last_name" form:"last_name" binding:"required"`
	MobileNo      string `json:"mobile_no" form:"mobile_no" binding:"required"`
	CompanyName   string `json:"company_name" form:"company_name" binding:"required"`
	Department    string `json:"department" form:"department" binding:"required"`
	Designation   string `json:"designation" form:"designation" binding:"required"`
	Location      string `json:"location" form:"location" binding:"required"`
	PersonToMeet  string `json:"person_to_meet" form:"person_to_meet" binding:"required"`
	PurposeToMeet string `json:"purpose_to_meet" form:"purpose_to_meet" binding:"required"`
	Email         string `json:"email" form:"email" binding:"required,email"`
	AssetDetails  string `json:"assetdetails" form:"assetdetails"`
	CardNumber    string `json:"cardno" form:"cardno"`
	VehicleDetail string `json:"vehicle_detail" form:"vehicle_detail"`
	// VisitorPhoto  string `json:"visitor_photo" form:"visitor_photo"`
	CheckIn       string `json:"checkIn" binding:"omitempty,datetime=2006-01-02 15:04:05"`
	Status        string `json:"status" binding:"omitempty,oneof=CHECKEDIN CHECKEDOUT"`
}

type UpdateVisitorRequest struct {
	FirstName      *string `json:"first_name,omitempty" form:"first_name"`
	LastName       *string `json:"last_name,omitempty" form:"last_name"`
	MobileNo      *string `json:"mobile_no,omitempty" form:"mobile_no"`
	CompanyName   *string `json:"company_name,omitempty" form:"company_name"`
	Department    *string `json:"department,omitempty" form:"department"`
	Designation   *string `json:"designation,omitempty" form:"designation"`
	Location      *string `json:"location,omitempty" form:"location"`
	PersonToMeet  *string `json:"person_to_meet,omitempty" form:"person_to_meet"`
	PurposeToMeet *string `json:"purpose_to_meet,omitempty" form:"purpose_to_meet"`
	Email         *string `json:"email,omitempty" form:"email" binding:"omitempty,email"`
	AssetDetails  *string `json:"assetdetails,omitempty" form:"assetdetails"`
	CardNumber    *string `json:"cardno,omitempty" form:"cardno"`
	VehicleDetail *string `json:"vehicle_detail,omitempty" form:"vehicle_detail"`
	// VisitorPhoto  *string `json:"visitor_photo,omitempty" form:"visitor_photo"`
	IsDeleted     *bool   `json:"is_deleted,omitempty"`
	CheckOut      *string `json:"checkOut,omitempty" binding:"omitempty,datetime=2006-01-02 15:04:05"`
	Status        *string `json:"status,omitempty" binding:"omitempty,oneof=CHECKEDIN CHECKEDOUT"`
}

/* ---------- constructors ---------- */

func NewCreateVisitorRequest() *CreateVisitorRequest {
	return &CreateVisitorRequest{}
}

func NewUpdateVisitorRequest() *UpdateVisitorRequest {
	return &UpdateVisitorRequest{}
}

/* ---------- validation ---------- */

func (r *CreateVisitorRequest) Validate(c *gin.Context) error {
	if err := validations.ValidateStruct(r); err != nil {
		return err
	}
	return nil
}

func (r *UpdateVisitorRequest) Validate(c *gin.Context) error {
	if err := validations.ValidateStruct(r); err != nil {
		return err
	}
	return nil
}
