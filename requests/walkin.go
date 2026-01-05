package requests

import (
	"shared/pkgs/validations"

	"github.com/gin-gonic/gin"
)

type CreateWalkinRequest struct {
	FirstName     string `json:"first_name" form:"first_name" binding:"required"`
	LastName      string `json:"last_name" form:"last_name" binding:"required"`
	Email         string `json:"email" form:"email" binding:"required,email"`
	MobileNo      string `json:"mobile_no" form:"mobile_no" binding:"required"`
	CompanyName   string `json:"company_name" form:"company_name" binding:"required"`
	PersonToMeet  string `json:"person_to_meet" form:"person_to_meet" binding:"required"`
	PurposeToMeet string `json:"purpose_to_meet" form:"purpose_to_meet" binding:"required"`
	CheckIn       string `json:"checkIn" binding:"omitempty,datetime=2006-01-02 15:04:05"`
	Status        string `json:"status" binding:"omitempty,oneof=CHECKEDIN CHECKEDOUT"`
}

type UpdateWalkinRequest struct {
	FirstName     *string `json:"first_name,omitempty" form:"first_name"`
	LastName      *string `json:"last_name,omitempty" form:"last_name"`
	Email         *string `json:"email,omitempty" form:"email" binding:"omitempty,email"`
	MobileNo      *string `json:"mobile_no,omitempty" form:"mobile_no"`
	CompanyName   *string `json:"company_name,omitempty" form:"company_name"`
	PersonToMeet  *string `json:"person_to_meet,omitempty" form:"person_to_meet"`
	PurposeToMeet *string `json:"purpose_to_meet,omitempty" form:"purpose_to_meet"`
	IsDeleted     *bool   `json:"is_deleted,omitempty"`
	CheckOut      *string `json:"checkOut,omitempty" binding:"omitempty,datetime=2006-01-02 15:04:05"`
	Status        *string `json:"status,omitempty" binding:"omitempty,oneof=CHECKEDIN CHECKEDOUT"`
}

/* ---------- constructors ---------- */

func NewCreateWalkinRequest() *CreateWalkinRequest {
	return &CreateWalkinRequest{}
}

func NewUpdateWalkinRequest() *UpdateWalkinRequest {
	return &UpdateWalkinRequest{}
}

/* ---------- validation ---------- */

func (r *CreateWalkinRequest) Validate(c *gin.Context) error {
	if err := validations.ValidateStruct(r); err != nil {
		return err
	}
	return nil
}

func (r *UpdateWalkinRequest) Validate(c *gin.Context) error {
	if err := validations.ValidateStruct(r); err != nil {
		return err
	}
	return nil
}
