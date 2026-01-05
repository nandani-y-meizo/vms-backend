package requests

import (
	"shared/pkgs/validations"

	"github.com/gin-gonic/gin"
)


type CreateLocationRequest struct {
	Branch   string `json:"branch" form:"branch" binding:"required"`
	Address  string `json:"address" form:"address" binding:"required"`
	Capacity int    `json:"capacity" form:"capacity" binding:"required,gte=0"`
	Status   string `json:"status" form:"status" binding:"omitempty,oneof=Active Maintenance"`
}


type UpdateLocationRequest struct {
	Branch    *string `json:"branch,omitempty" form:"branch"`
	Address   *string `json:"address,omitempty" form:"address"`
	Capacity  *int    `json:"capacity,omitempty" form:"capacity" binding:"omitempty,gte=0"`
	Status    *string `json:"status,omitempty" form:"status" binding:"omitempty,oneof=Active Maintenance"`
	IsDeleted *bool   `json:"is_deleted,omitempty" form:"is_deleted"`
}

//constructors
func NewCreateLocationRequest() *CreateLocationRequest {
	return &CreateLocationRequest{}
}

func NewUpdateLocationRequest() *UpdateLocationRequest {
	return &UpdateLocationRequest{}
}

//validation
func (r *CreateLocationRequest) Validate(c *gin.Context) error {
	if err := validations.ValidateStruct(r); err != nil {
		return err
	}
	return nil
}

func (r *UpdateLocationRequest) Validate(c *gin.Context) error {
	if err := validations.ValidateStruct(r); err != nil {
		return err
	}
	return nil
}
