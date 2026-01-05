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

const PreRegistrationCollection = "pre_registrations"

// ================== SERVICE INTERFACE ==================

type PreRegistrationService interface {
	Create(ctx context.Context, companyCode string, req *requests.CreatePreRegistrationRequest) (*models.PreRegistration, error)
	GetAll(ctx context.Context, companyCode string) ([]*models.PreRegistration, error)
	GetByID(ctx context.Context, companyCode string, id string) (*models.PreRegistration, error)
	GetByUUIDs(ctx context.Context, companyCode string, ids []string) ([]*models.PreRegistration, error) 
	Update(ctx context.Context, companyCode string, id string, req *requests.UpdatePreRegistrationRequest) (*models.PreRegistration, error)
	Delete(ctx context.Context, companyCode string, id string) error
}


// ================== SERVICE STRUCT ==================

type preRegistrationService struct{}

func NewPreRegistrationService() *preRegistrationService {
	return &preRegistrationService{}
}

// ================== CREATE PRE-REGISTRATION ==================

func (s *preRegistrationService)Create(
	ctx context.Context,
	companyCode string,
	req *requests.CreatePreRegistrationRequest,
) (*models.PreRegistration, error) {

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).
		Collection(PreRegistrationCollection)

	preReg := models.NewPreRegistration()
	if preReg == nil {
		return nil, errors.New("failed to create pre-registration model")
	}

	preReg.Bind(req)

	_, err := collection.InsertOne(ctx, preReg)
	if err != nil {
		return nil, err
	}

	return preReg, nil
}

// ================== GET ALL PRE-REGISTRATIONS ==================

func (s *preRegistrationService) GetAll(
	ctx context.Context,
	companyCode string,
) ([]*models.PreRegistration, error) {

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).
		Collection(PreRegistrationCollection)

	cursor, err := collection.Find(ctx, bson.M{"is_deleted": false})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var list []*models.PreRegistration
	if err := cursor.All(ctx, &list); err != nil {
		return nil, err
	}

	return list, nil
}

// ================== GET PRE-REGISTRATION BY ID ==================

func (s *preRegistrationService) GetByID(
	ctx context.Context,
	companyCode string,
	id string,
) (*models.PreRegistration, error) {

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).
		Collection(PreRegistrationCollection)

	filter := bson.M{"entity_id": id}
	if oid, err := primitive.ObjectIDFromHex(id); err == nil {
		filter = bson.M{"_id": oid}
	}

	var preReg models.PreRegistration
	err := collection.FindOne(ctx, filter).Decode(&preReg)

	if err == mongo.ErrNoDocuments {
		return nil, errors.New("pre-registration not found")
	}
	if err != nil {
		return nil, err
	}

	return &preReg, nil
}

// ================== GET PRE-REGISTRATIONS BY UUIDs ==================

func (s *preRegistrationService) GetByUUIDs(
	ctx context.Context,
	companyCode string,
	ids []string,
) ([]*models.PreRegistration, error) {

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).
		Collection(PreRegistrationCollection)

	cursor, err := collection.Find(ctx, bson.M{
		"entity_id": bson.M{"$in": ids},
		"is_deleted": false, // optional but recommended
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var preRegs []*models.PreRegistration
	if err := cursor.All(ctx, &preRegs); err != nil {
		return nil, err
	}

	return preRegs, nil
}






// ================== UPDATE PRE-REGISTRATION ==================

func (s *preRegistrationService) Update(
	ctx context.Context,
	companyCode string,
	id string,
	req *requests.UpdatePreRegistrationRequest,
) (*models.PreRegistration, error) {

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).
		Collection(PreRegistrationCollection)

	updateFields := bson.M{}

	if req.FirstName != nil {
		updateFields["first_name"] = *req.FirstName
	}
	if req.LastName != nil {
		updateFields["last_name"] = *req.LastName
	}
	if req.Email != nil {
		updateFields["email"] = *req.Email
	}
	if req.CompanyName != nil {
		updateFields["company_name"] = *req.CompanyName
	}
	if req.Date != nil {
		updateFields["date"] = *req.Date
	}
	if req.Time != nil {
		updateFields["time"] = *req.Time
	}
	if req.PurposeToMeet != nil {
		updateFields["purpose_of_meet"] = *req.PurposeToMeet
	}
	if req.AdditionNote != nil {
		updateFields["addition_note"] = *req.AdditionNote
	}
	if req.IsDeleted != nil {
		updateFields["is_deleted"] = *req.IsDeleted
	}

	updateFields["updated_at"] = time.Now().UTC()

	filter := bson.M{"entity_id": id}
	if oid, err := primitive.ObjectIDFromHex(id); err == nil {
		filter = bson.M{"_id": oid}
	}

	result, err := collection.UpdateOne(
		ctx,
		filter,
		bson.M{"$set": updateFields},
	)
	if err != nil {
		return nil, err
	}

	if result.MatchedCount == 0 {
		return nil, errors.New("pre-registration not found")
	}

	var updated models.PreRegistration
	_ = collection.FindOne(ctx, filter).Decode(&updated)

	return &updated, nil
}

// ================== DELETE PRE-REGISTRATION (SOFT DELETE) ==================

func (s *preRegistrationService) Delete(
	ctx context.Context,
	companyCode string,
	id string,
) error {

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).
		Collection(PreRegistrationCollection)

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
		return errors.New("pre-registration not found")
	}

	return nil
}
