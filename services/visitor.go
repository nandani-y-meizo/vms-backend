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

const VisitorCollection = "visitors"

// ================== SERVICE INTERFACE ==================

type VisitorService interface {
	Create(ctx context.Context, companyCode string, req *requests.CreateVisitorRequest) (*models.Visitor, error)
	GetAll(ctx context.Context, companyCode string) ([]*models.Visitor, error)
	GetByID(ctx context.Context, companyCode string, id string) (*models.Visitor, error)
	GetByUUIDs(ctx context.Context, companyCode string, ids []string) ([]*models.Visitor, error)
	Update(ctx context.Context, companyCode string, id string, req *requests.UpdateVisitorRequest) (*models.Visitor, error)
	Delete(ctx context.Context, companyCode string, id string) error
}

// ================== SERVICE STRUCT ==================

type visitorService struct{}

func NewVisitorService() VisitorService {
	return &visitorService{}
}

// ================== CREATE VISITOR ==================

func (s *visitorService) Create(
	ctx context.Context,
	companyCode string,
	req *requests.CreateVisitorRequest,
) (*models.Visitor, error) {

	if !utils.IsValidPhone(req.MobileNo) {
		return nil, errors.New("mobile number must be exactly 10 digits")
	}

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).Collection(VisitorCollection)

	visitor := models.NewVisitor()
	if visitor == nil {
		return nil, errors.New("failed to create visitor model")
	}

	checkInTime := time.Now().UTC()
	if req.CheckIn != "" {
		var err error
		checkInTime, err = time.Parse("2006-01-02 15:04:05", req.CheckIn)
		if err != nil {
			return nil, errors.New("checkIn must be in format 2006-01-02 15:04:05")
		}
		checkInTime = checkInTime.UTC()
	}

	if req.Status == "" {
		req.Status = "CHECKEDIN"
	}

	visitor.Bind(req)
	visitor.CheckIn = checkInTime
	visitor.Status = req.Status

	_, err := collection.InsertOne(ctx, visitor)
	if err != nil {
		return nil, err
	}

	fmt.Println("Visitor created successfully")
	return visitor, nil
}

// ================== GET ALL VISITORS ==================

func (s *visitorService) GetAll(
	ctx context.Context,
	companyCode string,
) ([]*models.Visitor, error) {

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).Collection(VisitorCollection)

	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var visitors []*models.Visitor
	if err := cursor.All(ctx, &visitors); err != nil {
		return nil, err
	}

	return visitors, nil
}

// ================== GET VISITOR BY ID ==================

func (s *visitorService) GetByID(
	ctx context.Context,
	companyCode string,
	id string,
) (*models.Visitor, error) {

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).Collection(VisitorCollection)

	filter := bson.M{"entity_id": id}
	if oid, err := primitive.ObjectIDFromHex(id); err == nil {
		filter = bson.M{"_id": oid}
	}

	var visitor models.Visitor
	err := collection.FindOne(ctx, filter).Decode(&visitor)

	if err == mongo.ErrNoDocuments {
		return nil, errors.New("visitor not found")
	}
	if err != nil {
		return nil, err
	}

	return &visitor, nil
}

// ================== GET VISITORS BY UUIDs ==================

func (s *visitorService) GetByUUIDs(
	ctx context.Context,
	companyCode string,
	ids []string,
) ([]*models.Visitor, error) {

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).Collection(VisitorCollection)

	cursor, err := collection.Find(ctx, bson.M{
		"entity_id": bson.M{"$in": ids},
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var visitors []*models.Visitor
	if err := cursor.All(ctx, &visitors); err != nil {
		return nil, err
	}

	return visitors, nil
}

// ================== UPDATE VISITOR ==================

func (s *visitorService) Update(
	ctx context.Context,
	companyCode string,
	id string,
	req *requests.UpdateVisitorRequest,
) (*models.Visitor, error) {

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).Collection(VisitorCollection)

	updateFields := bson.M{}

	if req.FirstName != nil {
		updateFields["first_name"] = *req.FirstName
	}
	if req.LastName != nil {
		updateFields["last_name"] = *req.LastName
	}
	if req.MobileNo != nil {
		if !utils.IsValidPhone(*req.MobileNo) {
			return nil, errors.New("mobile number must be exactly 10 digits")
		}
		updateFields["mobile_no"] = *req.MobileNo
	}
	if req.CompanyName != nil {
		updateFields["company_name"] = *req.CompanyName
	}
	if req.Department != nil {
		updateFields["department"] = *req.Department
	}
	if req.Designation != nil {
		updateFields["designation"] = *req.Designation
	}
	if req.Location != nil {
		updateFields["location"] = *req.Location
	}
	if req.PersonToMeet != nil {
		updateFields["person_to_meet"] = *req.PersonToMeet
	}
	if req.PurposeToMeet != nil {
		updateFields["purpose_to_meet"] = *req.PurposeToMeet
	}
	if req.Email != nil {
		updateFields["email"] = *req.Email
	}
	if req.AssetDetails != nil {
		updateFields["assetdetails"] = *req.AssetDetails
	}
	if req.CardNumber != nil {
		updateFields["cardno"] = *req.CardNumber
	}
	if req.VehicleDetail != nil {
		updateFields["vehicle_detail"] = *req.VehicleDetail
	}
	if req.IsDeleted != nil {
		updateFields["is_deleted"] = *req.IsDeleted
	}
	if req.CheckOut != nil {
		checkOutTime, err := time.Parse("2006-01-02 15:04:05", *req.CheckOut)
		if err != nil {
			return nil, errors.New("checkOut must be in format 2006-01-02 15:04:05")
		}
		updateFields["check_out"] = checkOutTime
	}
	if req.Status != nil {
		updateFields["status"] = *req.Status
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
		return nil, errors.New("visitor not found")
	}

	var updated models.Visitor
	_ = collection.FindOne(ctx, filter).Decode(&updated)

	return &updated, nil
}

// ================== DELETE VISITOR ==================

func (s *visitorService) Delete(
	ctx context.Context,
	companyCode string,
	id string,
) error {

	db := storage.GetMongo()
	collection := db.Database(fmt.Sprintf("company_%s", companyCode)).Collection(VisitorCollection)

	filter := bson.M{"entity_id": id}
	if oid, err := primitive.ObjectIDFromHex(id); err == nil {
		filter = bson.M{"_id": oid}
	}

	result, err := collection.DeleteOne(ctx, filter)
	if err != nil {
		return err
	}

	if result.DeletedCount == 0 {
		return errors.New("visitor not found")
	}

	return nil
}
