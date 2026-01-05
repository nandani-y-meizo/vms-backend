package requests

import (
	"shared/pkgs/validations"

	"github.com/gin-gonic/gin"
)



type CreatePreRegistrationRequest struct {

	FirstName      string `json:"first_name" form:"first_name" binding:"required"`
	LastName       string `json:"last_name" form:"last_name" binding:"required"`
	Email          string `json:"email" form:"email" binding:"required,email"`
	CompanyName    string `json:"company_name" form:"company_name" binding:"required"`

	Date           string `json:"date" form:"date" binding:"required,datetime=2006-01-02"` // YYYY-MM-DD
	Time           string `json:"time" form:"time" binding:"required,datetime=15:04"`      // HH:mm

	PurposeToMeet  string `json:"purpose_of_meet" form:"purpose_of_meet" binding:"required"`
	AdditionNote   string `json:"addition_note" form:"addition_note"`
}


type UpdatePreRegistrationRequest struct {

	FirstName      *string `json:"first_name,omitempty" form:"first_name"`
	LastName       *string `json:"last_name,omitempty" form:"last_name"`
	Email          *string `json:"email,omitempty" form:"email" binding:"omitempty,email"`
	CompanyName    *string `json:"company_name,omitempty" form:"company_name"`

	Date           *string `json:"date,omitempty" form:"date" binding:"omitempty,datetime=2006-01-02"`
	Time           *string `json:"time,omitempty" form:"time" binding:"omitempty,datetime=15:04"`

	PurposeToMeet  *string `json:"purpose_of_meet,omitempty" form:"purpose_of_meet"`
	AdditionNote   *string `json:"addition_note,omitempty" form:"addition_note"`
	IsDeleted      *bool   `json:"is_deleted,omitempty"`
}

//constructors

func NewCreatePreRegistrationRequest() *CreatePreRegistrationRequest {
	return &CreatePreRegistrationRequest{}
}

func NewUpdatePreRegistrationRequest() *UpdatePreRegistrationRequest {
	return &UpdatePreRegistrationRequest{}
}

//validation

func (r *CreatePreRegistrationRequest) Validate(c *gin.Context) error {
	if err := validations.ValidateStruct(r); err != nil {
		return err
	}
	return nil
}

func (r *UpdatePreRegistrationRequest) Validate(c *gin.Context) error {
	if err := validations.ValidateStruct(r); err != nil {
		return err
	}
	return nil
}
