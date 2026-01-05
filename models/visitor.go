package models

import (
	"time"
    "shared/pkgs/uuids"
	"github.com/nandani-y-meizo/visiter-backend/requests"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Visitor struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	EntityID      string             `bson:"entity_id" json:"entity_id"`
	FirstName      string             `bson:"first_name" json:"first_name"`
	LastName       string             `bson:"last_name" json:"last_name"`
	MobileNo      string             `bson:"mobile_no" json:"mobile_no"`
	CompanyName   string             `bson:"company_name" json:"company_name"`
	Department    string             `bson:"department" json:"department"`
	Designation   string             `bson:"designation" json:"designation"`
	Location      string             `bson:"location" json:"location"`
	PersonToMeet  string             `bson:"person_to_meet" json:"person_to_meet"`
	PurposeToMeet string             `bson:"purpose_to_meet" json:"purpose_to_meet"`
	Email         string             `bson:"email" json:"email"`
	AssetDetails  string             `bson:"assetdetails" json:"assetdetails"`
	CardNumber    string             `bson:"cardno" json:"cardno"`
	VehicleDetail string             `bson:"vehicle_detail" json:"vehicle_detail"`
	// VisitorPhoto  string             `bson:"visitor_photo" json:"visitor_photo"`
	IsDeleted     bool               `bson:"is_deleted" json:"is_deleted"`

	CheckIn  time.Time  `bson:"check_in" json:"checkIn"`
	CheckOut *time.Time `bson:"check_out,omitempty" json:"checkOut,omitempty"`
	Status   string     `bson:"status" json:"status"`

	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}

type UpdateVisitor struct {
	FirstName     *string    `bson:"first_name,omitempty" json:"first_name,omitempty"`
	LastName      *string    `bson:"last_name,omitempty" json:"last_name,omitempty"`
	MobileNo      *string `bson:"mobile_no,omitempty" json:"mobile_no,omitempty"`
	CompanyName   *string `bson:"company_name,omitempty" json:"company_name,omitempty"`
	Department    *string `bson:"department,omitempty" json:"department,omitempty"`
	Designation   *string `bson:"designation,omitempty" json:"designation,omitempty"`
	Location      *string `bson:"location,omitempty" json:"location,omitempty"`
	PersonToMeet  *string `bson:"person_to_meet,omitempty" json:"person_to_meet,omitempty"`
	PurposeToMeet *string `bson:"purpose_to_meet,omitempty" json:"purpose_to_meet,omitempty"`
	Email         *string `bson:"email,omitempty" json:"email,omitempty"`
	AssetDetails  *string `bson:"assetdetails,omitempty" json:"assetdetails,omitempty"`
	CardNumber    *string `bson:"cardno,omitempty" json:"cardno,omitempty"`
	VehicleDetail *string `bson:"vehicle_detail,omitempty" json:"vehicle_detail,omitempty"`
	// VisitorPhoto  *string `bson:"visitor_photo,omitempty" json:"visitor_photo,omitempty"`
	IsDeleted     *bool   `bson:"is_deleted,omitempty" json:"is_deleted,omitempty"`
}

// ================== CONSTRUCTOR ==================

func NewVisitor() *Visitor {
	now := time.Now().UTC()
	id := primitive.NewObjectID()
	entityID, err := uuids.NewUUID5(id.Hex(), uuids.OidNamespace)
	if err != nil {
		return nil
	}

	return &Visitor{
		ID:        id,
		EntityID:  entityID,
		IsDeleted: false,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func NewUpdateVisitor() *UpdateVisitor {
	return &UpdateVisitor{}
}

// ================== BIND CREATE ==================

func (v *Visitor) Bind(request *requests.CreateVisitorRequest) {
	v.FirstName = request.FirstName
	v.LastName = request.LastName
	v.MobileNo = request.MobileNo
	v.CompanyName = request.CompanyName
	v.Department = request.Department
	v.Designation = request.Designation
	v.Location = request.Location
	v.PersonToMeet = request.PersonToMeet
	v.PurposeToMeet = request.PurposeToMeet
	v.Email = request.Email
	v.AssetDetails = request.AssetDetails
	v.CardNumber = request.CardNumber
	v.VehicleDetail = request.VehicleDetail
	// v.VisitorPhoto = request.VisitorPhoto
}

// ================== BIND UPDATE ==================

func (up *UpdateVisitor) Bind(request *requests.UpdateVisitorRequest) {
	if request.FirstName != nil {
		up.FirstName = request.FirstName
	}
	if request.LastName != nil {
		up.LastName = request.LastName
	}
	if request.MobileNo != nil {
		up.MobileNo = request.MobileNo
	}
	if request.CompanyName != nil {
		up.CompanyName = request.CompanyName
	}
	if request.Department != nil {
		up.Department = request.Department
	}
	if request.Designation != nil {
		up.Designation = request.Designation
	}
	if request.Location != nil {
		up.Location = request.Location
	}
	if request.PersonToMeet != nil {
		up.PersonToMeet = request.PersonToMeet
	}
	if request.PurposeToMeet != nil {
		up.PurposeToMeet = request.PurposeToMeet
	}
	if request.Email != nil {
		up.Email = request.Email
	}
	if request.AssetDetails != nil {
		up.AssetDetails = request.AssetDetails
	}
	if request.CardNumber != nil {
		up.CardNumber = request.CardNumber
	}
	if request.VehicleDetail != nil {
		up.VehicleDetail = request.VehicleDetail
	}
	// if request.VisitorPhoto != nil {
	// 	up.VisitorPhoto = request.VisitorPhoto
	// }
}
