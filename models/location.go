package models

import (
    "time"
    "shared/pkgs/uuids"
    "go.mongodb.org/mongo-driver/bson/primitive"
    "github.com/nandani-y-meizo/visiter-backend/requests"
)

type Location struct {
    ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
    EntityID  string             `bson:"entity_id" json:"entity_id"`
    Branch    string             `bson:"branch" json:"branch"`
    Address   string             `bson:"address" json:"address"`
    Capacity  int                `bson:"capacity" json:"capacity"`
    Status    string             `bson:"status" json:"status"`
    IsDeleted bool               `bson:"is_deleted" json:"is_deleted"`
    CreatedAt time.Time          `bson:"created_at" json:"created_at"`
    UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
}

type UpdateLocation struct {
    Branch    *string    `bson:"branch,omitempty" json:"branch,omitempty"`
    Address   *string    `bson:"address,omitempty" json:"address,omitempty"`
    Capacity  *int       `bson:"capacity,omitempty" json:"capacity,omitempty"`
    Status    *string    `bson:"status,omitempty" json:"status,omitempty"`
    IsDeleted *bool      `bson:"is_deleted,omitempty" json:"is_deleted,omitempty"`
    UpdatedAt *time.Time `bson:"updated_at,omitempty" json:"updated_at,omitempty"`
}

// ================== CONSTRUCTOR ==================

func NewLocation() *Location {
    now := time.Now().UTC()
    id := primitive.NewObjectID()

    entityID, err := uuids.NewUUID5(id.Hex(), uuids.OidNamespace)
	if err != nil {
		return nil
	}

    return &Location{
        ID:        id,
        EntityID:  entityID,
        Status:    "Active",
        IsDeleted: false,
        CreatedAt: now,
        UpdatedAt: now,
    }
}

// ================== BIND CREATE REQUEST ==================

func (l *Location) Bind(req *requests.CreateLocationRequest) {
    l.Branch = req.Branch
    l.Address = req.Address
    l.Capacity = req.Capacity
    l.Status = req.Status
}

// ================== BIND UPDATE REQUEST ==================

func (ul *UpdateLocation) Bind(req *requests.UpdateLocationRequest) {
    if req.Branch != nil {
        ul.Branch = req.Branch
    }
    if req.Address != nil {
        ul.Address = req.Address
    }
    if req.Capacity != nil {
        ul.Capacity = req.Capacity
    }
    if req.Status != nil {
        ul.Status = req.Status
    }
    if req.IsDeleted != nil {
        ul.IsDeleted = req.IsDeleted
    }

    now := time.Now().UTC()
    ul.UpdatedAt = &now
}
