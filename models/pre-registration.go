package models

import (
	"time"
    "shared/pkgs/uuids"
	"github.com/nandani-y-meizo/visiter-backend/requests"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type PreRegistration struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	EntityID       string             `bson:"entity_id" json:"entity_id"`
	FirstName      string             `bson:"first_name" json:"first_name"`
	LastName       string             `bson:"last_name" json:"last_name"`
	Email          string             `bson:"email" json:"email"`
	CompanyName    string             `bson:"company_name" json:"company_name"`

	Date           string             `bson:"date" json:"date"` 
	Time           string             `bson:"time" json:"time"` 

	PurposeToMeet  string             `bson:"purpose_of_meet" json:"purpose_of_meet"`
	AdditionNote   string             `bson:"addition_note" json:"addition_note"`

	IsDeleted      bool               `bson:"is_deleted" json:"is_deleted"`
	CreatedAt      time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt      time.Time          `bson:"updated_at" json:"updated_at"`
}

type UpdatePreRegistration struct {
	FirstName     *string    `bson:"first_name,omitempty" json:"first_name,omitempty"`
	LastName      *string    `bson:"last_name,omitempty" json:"last_name,omitempty"`
	Email         *string    `bson:"email,omitempty" json:"email,omitempty"`
	CompanyName   *string    `bson:"company_name,omitempty" json:"company_name,omitempty"`
	Date          *string    `bson:"date,omitempty" json:"date,omitempty"`
	Time          *string    `bson:"time,omitempty" json:"time,omitempty"`
	PurposeToMeet *string    `bson:"purpose_of_meet,omitempty" json:"purpose_of_meet,omitempty"`
	AdditionNote  *string    `bson:"addition_note,omitempty" json:"addition_note,omitempty"`
	IsDeleted     *bool      `bson:"is_deleted,omitempty" json:"is_deleted,omitempty"`
	UpdatedAt     *time.Time `bson:"updated_at,omitempty" json:"updated_at,omitempty"`
}


func NewPreRegistration() *PreRegistration {
	now := time.Now().UTC()
	id := primitive.NewObjectID()
	
	entityID, err := uuids.NewUUID5(id.Hex(), uuids.OidNamespace)
	if err != nil {
		return nil
	}

	return &PreRegistration{
		ID:        id,
		EntityID:  entityID,
		IsDeleted: false,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func (p *PreRegistration) Bind(req *requests.CreatePreRegistrationRequest) {
	p.FirstName = req.FirstName
	p.LastName = req.LastName
	p.Email = req.Email
	p.CompanyName = req.CompanyName
	p.Date = req.Date
	p.Time = req.Time
	p.PurposeToMeet = req.PurposeToMeet
	p.AdditionNote = req.AdditionNote
}
func (up *UpdatePreRegistration) Bind(req *requests.UpdatePreRegistrationRequest) {
	if req.FirstName != nil {
		up.FirstName = req.FirstName
	}
	if req.LastName != nil {
		up.LastName = req.LastName
	}
	if req.Email != nil {
		up.Email = req.Email
	}
	if req.CompanyName != nil {
		up.CompanyName = req.CompanyName
	}
	if req.Date != nil {
		up.Date = req.Date
	}
	if req.Time != nil {
		up.Time = req.Time
	}
	if req.PurposeToMeet != nil {
		up.PurposeToMeet = req.PurposeToMeet
	}
	if req.AdditionNote != nil {
		up.AdditionNote = req.AdditionNote
	}

	now := time.Now().UTC()
	up.UpdatedAt = &now
}
