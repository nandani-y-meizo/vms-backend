package models

import (
	"shared/types"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID          string             `bson:"user_id,omitempty" json:"user_id"`
	Attributes      types.JSONB        `bson:"attributes,omitempty" json:"attributes"`
	Claims          types.JSONB        `bson:"claims,omitempty" json:"claims"`
	IsPasswordReset bool               `bson:"is_password_reset,omitempty" json:"is_password_reset"`
	Password        *string            `bson:"password,omitempty" json:"-"`
	CreatedAt       time.Time          `bson:"created_at,omitempty" json:"created_at"`
	UpdatedAt       time.Time          `bson:"updated_at,omitempty" json:"updated_at"`
}

type DocumentMaster struct {
	Id                primitive.ObjectID `json:"id" bson:"_id"`
	EntityID          string             `json:"entity_id" bson:"entity_id"`
	CompanyCode       string             `json:"company_code" bson:"company_code"`
	DocumentType      string             `json:"document_type" bson:"document_type"`
	DocumentName      string             `json:"document_name" bson:"document_name"`
	DocumentURL       string             `json:"document_url" bson:"document_url"`
	DocumentExtension string             `json:"document_extension" bson:"document_extension"`
	Mode              string             `json:"mode" bson:"mode"`
	Status            string             `json:"status" bson:"status"`
	DocumentCreatedAt time.Time          `json:"document_created_at" bson:"document_created_at"`
	DocumentUpdatedAt time.Time          `json:"document_updated_at" bson:"document_updated_at"`
}

func NewUser() *User {
	return &User{}
}

func NewDocumentMaster() *DocumentMaster {
	return &DocumentMaster{}
}
