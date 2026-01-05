package models

import (
	"time"

	"github.com/nandani-y-meizo/visiter-backend/requests"
	"shared/pkgs/uuids"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ================== MODEL ==================

type Walkin struct {
	
	ID primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	EntityID string `bson:"entity_id" json:"entity_id"`

	FirstName     string  `bson:"first_name" json:"first_name"`
	LastName      string  `bson:"last_name" json:"last_name"`
	Email         string  `bson:"email" json:"email"`
	MobileNo      *string `bson:"mobile_no,omitempty" json:"mobile_no,omitempty"`
	CompanyName   string  `bson:"company_name" json:"company_name"`
	PersonToMeet  string  `bson:"person_to_meet" json:"person_to_meet"`
	PurposeToMeet string  `bson:"purpose_of_meet" json:"purpose_of_meet"`

	CheckIn  time.Time  `bson:"check_in" json:"check_in"`
	CheckOut *time.Time `bson:"check_out,omitempty" json:"check_out,omitempty"`

	Status    string `bson:"status" json:"status"`
	IsDeleted bool   `bson:"is_deleted" json:"is_deleted"`

	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}

// ================== UPDATE MODEL ==================

type UpdateWalkin struct {
	FirstName     *string    `bson:"first_name,omitempty" json:"first_name,omitempty"`
	LastName      *string    `bson:"last_name,omitempty" json:"last_name,omitempty"`
	Email         *string    `bson:"email,omitempty" json:"email,omitempty"`
	MobileNo      *string    `bson:"mobile_no,omitempty" json:"mobile_no,omitempty"`
	CompanyName   *string    `bson:"company_name,omitempty" json:"company_name,omitempty"`
	PersonToMeet  *string    `bson:"person_to_meet,omitempty" json:"person_to_meet,omitempty"`
	PurposeToMeet *string    `bson:"purpose_of_meet,omitempty" json:"purpose_of_meet,omitempty"`
	Status        *string    `bson:"status,omitempty" json:"status,omitempty"`
	IsDeleted     *bool      `bson:"is_deleted,omitempty" json:"is_deleted,omitempty"`
	UpdatedAt     *time.Time `bson:"updated_at,omitempty" json:"updated_at,omitempty"`
}

// ================== CONSTRUCTORS ==================

func NewWalkin() *Walkin {
	now := time.Now().UTC()
	id := primitive.NewObjectID()

	entityID, err := uuids.NewUUID5(id.Hex(), uuids.OidNamespace)
	if err != nil {
		return nil
	}

	return &Walkin{
		ID:        id,
		EntityID:  entityID,
		Status:    "CHECKEDIN",
		CheckIn:   now,
		IsDeleted: false,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func NewUpdateWalkin() *UpdateWalkin {
	return &UpdateWalkin{}
}

// ================== BIND CREATE ==================

func (w *Walkin) Bind(req *requests.CreateWalkinRequest) {
	w.FirstName = req.FirstName
	w.LastName = req.LastName
	w.Email = req.Email
	if req.MobileNo != "" {
		w.MobileNo = &req.MobileNo 
	}
	w.CompanyName = req.CompanyName
	w.PersonToMeet = req.PersonToMeet
	w.PurposeToMeet = req.PurposeToMeet
}

// ================== BIND UPDATE ==================

func (uw *UpdateWalkin) Bind(req *requests.UpdateWalkinRequest) {
	if req.FirstName != nil {
		uw.FirstName = req.FirstName
	}
	if req.LastName != nil {
		uw.LastName = req.LastName
	}
	if req.Email != nil {
		uw.Email = req.Email
	}
	if req.MobileNo != nil {
		uw.MobileNo = req.MobileNo
	}
	if req.CompanyName != nil {
		uw.CompanyName = req.CompanyName
	}
	if req.PersonToMeet != nil {
		uw.PersonToMeet = req.PersonToMeet
	}
	if req.PurposeToMeet != nil {
		uw.PurposeToMeet = req.PurposeToMeet
	}
	if req.Status != nil {
		uw.Status = req.Status
	}
	if req.IsDeleted != nil {
		uw.IsDeleted = req.IsDeleted
	}

	now := time.Now().UTC()
	uw.UpdatedAt = &now
}
