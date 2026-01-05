package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"shared/utils"

	"github.com/nandani-y-meizo/visiter-backend/models"
	"github.com/nandani-y-meizo/visiter-backend/requests"
	"github.com/nandani-y-meizo/visiter-backend/storage"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

const WalkinCollection = "walkins"

// ================== SERVICE INTERFACE ==================

type WalkinService interface {
	Create(ctx context.Context, companyCode string, req *requests.CreateWalkinRequest) (*models.Walkin, error)
	GetAll(ctx context.Context, companyCode string) ([]*models.Walkin, error)
	GetByID(ctx context.Context, companyCode string, id string) (*models.Walkin, error)
	GetByUUIDs(ctx context.Context, companyCode string, ids []string) ([]*models.Walkin, error)
	Update(ctx context.Context, companyCode string, id string, req *requests.UpdateWalkinRequest) (*models.Walkin, error)
	Delete(ctx context.Context, companyCode string, id string) error
}

// ================== SERVICE STRUCT ==================

type walkinService struct{}

func NewWalkinService() WalkinService {
	return &walkinService{}
}

// ================== CREATE WALKIN ==================

func (s *walkinService) Create(
	ctx context.Context,
	companyCode string,
	req *requests.CreateWalkinRequest,
) (*models.Walkin, error) {

	if !utils.IsValidPhone(req.MobileNo) {
		return nil, errors.New("mobile number must be exactly 10 digits")
	}

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).
		Collection(WalkinCollection)

	walkin := models.NewWalkin()
	if walkin == nil {
		return nil, errors.New("failed to create walkin model")
	}

	// Parse check-in
	checkInTime := time.Now().UTC()
	if req.CheckIn != "" {
		t, err := time.Parse("2006-01-02 15:04:05", req.CheckIn)
		if err != nil {
			return nil, errors.New("check_in must be in format 2006-01-02 15:04:05")
		}
		checkInTime = t.UTC()
	}

	if req.Status == "" {
		req.Status = "CHECKEDIN"
	}

	walkin.Bind(req)
	walkin.CheckIn = checkInTime
	walkin.Status = req.Status

	_, err := collection.InsertOne(ctx, walkin)
	if err != nil {
		return nil, err
	}

	return walkin, nil
}

// ================== GET ALL WALKINS ==================

func (s *walkinService) GetAll(
	ctx context.Context,
	companyCode string,
) ([]*models.Walkin, error) {

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).
		Collection(WalkinCollection)

	cursor, err := collection.Find(ctx, bson.M{"is_deleted": false})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var list []*models.Walkin
	if err := cursor.All(ctx, &list); err != nil {
		return nil, err
	}

	return list, nil
}

// ================== GET WALKIN BY ID ==================

func (s *walkinService) GetByID(
	ctx context.Context,
	companyCode string,
	id string,
) (*models.Walkin, error) {

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).
		Collection(WalkinCollection)

	filter := bson.M{"entity_id": id}
	if oid, err := primitive.ObjectIDFromHex(id); err == nil {
		filter = bson.M{"_id": oid}
	}

	var walkin models.Walkin
	err := collection.FindOne(ctx, filter).Decode(&walkin)

	if err == mongo.ErrNoDocuments {
		return nil, errors.New("walkin not found")
	}
	if err != nil {
		return nil, err
	}

	return &walkin, nil
}

// ================== GET WALKINS BY UUIDs ==================

func (s *walkinService) GetByUUIDs(
	ctx context.Context,
	companyCode string,
	ids []string,
) ([]*models.Walkin, error) {

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).
		Collection(WalkinCollection)

	cursor, err := collection.Find(ctx, bson.M{
		"entity_id":  bson.M{"$in": ids},
		"is_deleted": false,
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var list []*models.Walkin
	if err := cursor.All(ctx, &list); err != nil {
		return nil, err
	}

	return list, nil
}

// ================== UPDATE WALKIN ==================

func (s *walkinService) Update(
	ctx context.Context,
	companyCode string,
	id string,
	req *requests.UpdateWalkinRequest,
) (*models.Walkin, error) {

	if !utils.IsValidPhonePtr(req.MobileNo) {
		return nil, errors.New("mobile number must be exactly 10 digits")
	}

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).
		Collection(WalkinCollection)

	update := bson.M{}

	if req.FirstName != nil {
		update["first_name"] = *req.FirstName
	}
	if req.LastName != nil {
		update["last_name"] = *req.LastName
	}
	if req.Email != nil {
		update["email"] = *req.Email
	}
	if req.MobileNo != nil {
		update["mobile_no"] = *req.MobileNo
	}
	if req.CompanyName != nil {
		update["company_name"] = *req.CompanyName
	}
	if req.PersonToMeet != nil {
		update["person_to_meet"] = *req.PersonToMeet
	}
	if req.PurposeToMeet != nil {
		update["purpose_of_meet"] = *req.PurposeToMeet
	}
	if req.Status != nil {
		update["status"] = *req.Status
	}
	if req.IsDeleted != nil {
		update["is_deleted"] = *req.IsDeleted
	}
	if req.CheckOut != nil {
		t, err := time.Parse("2006-01-02 15:04:05", *req.CheckOut)
		if err != nil {
			return nil, errors.New("check_out must be in format 2006-01-02 15:04:05")
		}
		update["check_out"] = t.UTC()
	}

	update["updated_at"] = time.Now().UTC()

	filter := bson.M{"entity_id": id}
	if oid, err := primitive.ObjectIDFromHex(id); err == nil {
		filter = bson.M{"_id": oid}
	}

	res, err := collection.UpdateOne(ctx, filter, bson.M{"$set": update})
	if err != nil {
		return nil, err
	}
	if res.MatchedCount == 0 {
		return nil, errors.New("walkin not found")
	}

	var updated models.Walkin
	_ = collection.FindOne(ctx, filter).Decode(&updated)

	return &updated, nil
}

// ================== DELETE WALKIN (SOFT DELETE) ==================

func (s *walkinService) Delete(
	ctx context.Context,
	companyCode string,
	id string,
) error {

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).
		Collection(WalkinCollection)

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

	res, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return errors.New("walkin not found")
	}

	return nil
}
