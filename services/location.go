package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/nandani-y-meizo/visiter-backend/models"
	"github.com/nandani-y-meizo/visiter-backend/requests"
	"github.com/nandani-y-meizo/visiter-backend/storage"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

const LocationCollection = "locations"


// ================== SERVICE INTERFACE ==================

type LocationService interface {
	Create(ctx context.Context, companyCode string, req *requests.CreateLocationRequest) (*models.Location, error)
	GetAll(ctx context.Context, companyCode string) ([]*models.Location, error)
	GetByID(ctx context.Context, companyCode string, id string) (*models.Location, error)
	GetByUUIDs(ctx context.Context, companyCode string, ids []string) ([]*models.Location, error)
	Update(ctx context.Context, companyCode string, id string, req *requests.UpdateLocationRequest) (*models.Location, error)
	Delete(ctx context.Context, companyCode string, id string) error
}


// ================== SERVICE STRUCT ==================

type locationService struct{}

func NewLocationService() LocationService {
	return &locationService{}
}


// ================== CREATE LOCATION ==================

func (s *locationService) Create(
	ctx context.Context,
	companyCode string,
	req *requests.CreateLocationRequest,
) (*models.Location, error) {

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).
		Collection(LocationCollection)

	location := models.NewLocation()
	if location == nil {
		return nil, errors.New("failed to create location model")
	}

	location.Bind(req)

	_, err := collection.InsertOne(ctx, location)
	if err != nil {
		return nil, err
	}

	return location, nil
}


// ================== GET ALL LOCATIONS ==================

func (s *locationService) GetAll(
	ctx context.Context,
	companyCode string,
) ([]*models.Location, error) {

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).
		Collection(LocationCollection)

	cursor, err := collection.Find(ctx, bson.M{"is_deleted": false})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var list []*models.Location
	if err := cursor.All(ctx, &list); err != nil {
		return nil, err
	}

	return list, nil
}


// ================== GET LOCATION BY ID ==================

func (s *locationService) GetByID(
	ctx context.Context,
	companyCode string,
	id string,
) (*models.Location, error) {

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).
		Collection(LocationCollection)

	filter := bson.M{"entity_id": id}
	if oid, err := primitive.ObjectIDFromHex(id); err == nil {
		filter = bson.M{"_id": oid}
	}

	var location models.Location
	err := collection.FindOne(ctx, filter).Decode(&location)

	if err == mongo.ErrNoDocuments {
		return nil, errors.New("location not found")
	}
	if err != nil {
		return nil, err
	}

	return &location, nil
}


// ================== GET LOCATIONS BY UUIDs ==================

func (s *locationService) GetByUUIDs(
	ctx context.Context,
	companyCode string,
	ids []string,
) ([]*models.Location, error) {

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).
		Collection(LocationCollection)

	cursor, err := collection.Find(ctx, bson.M{
		"entity_id": bson.M{"$in": ids},
		"is_deleted": false,
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var locations []*models.Location
	if err := cursor.All(ctx, &locations); err != nil {
		return nil, err
	}

	return locations, nil
}


// ================== UPDATE LOCATION ==================

func (s *locationService) Update(
	ctx context.Context,
	companyCode string,
	id string,
	req *requests.UpdateLocationRequest,
) (*models.Location, error) {

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).
		Collection(LocationCollection)

	update := bson.M{}
	if req.Branch != nil {
		update["branch"] = *req.Branch
	}
	if req.Address != nil {
		update["address"] = *req.Address
	}
	if req.Capacity != nil {
		update["capacity"] = *req.Capacity
	}
	if req.Status != nil {
		update["status"] = *req.Status
	}
	if req.IsDeleted != nil {
		update["is_deleted"] = *req.IsDeleted
	}

	update["updated_at"] = time.Now().UTC()

	filter := bson.M{"entity_id": id}
	if oid, err := primitive.ObjectIDFromHex(id); err == nil {
		filter = bson.M{"_id": oid}
	}

	result, err := collection.UpdateOne(ctx, filter, bson.M{"$set": update})
	if err != nil {
		return nil, err
	}

	if result.MatchedCount == 0 {
		return nil, errors.New("location not found")
	}

	var updated models.Location
	_ = collection.FindOne(ctx, filter).Decode(&updated)

	return &updated, nil
}


// ================== DELETE LOCATION (SOFT DELETE) ==================

func (s *locationService) Delete(
	ctx context.Context,
	companyCode string,
	id string,
) error {

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).
		Collection(LocationCollection)

	filter := bson.M{"entity_id": id}
	if oid, err := primitive.ObjectIDFromHex(id); err == nil {
		filter = bson.M{"_id": oid}
	}

	update := bson.M{
		"$set": bson.M{
			"is_deleted": true,
			"updated_at": time.Now().UTC(),
		},
	}

	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("location not found")
	}

	return nil
}
