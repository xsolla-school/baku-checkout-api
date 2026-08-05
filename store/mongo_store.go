package store

import (
	"context"
	"errors"
	"time"

	"checkout-api/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ReviewStore interface {
	CreateReview(ctx context.Context, review *models.Review) error
	GetReviewsByItem(ctx context.Context, itemID int) ([]*models.Review, error)
	GetReviewByID(ctx context.Context, reviewID string) (*models.Review, error)
	UpdateReview(ctx context.Context, reviewID string, update *models.Review) error
	DeleteReview(ctx context.Context, reviewID string) error
}

type MongoReviewStore struct {
	col *mongo.Collection
}

func NewMongoReviewStore(db *mongo.Database) *MongoReviewStore {
	return &MongoReviewStore{
		col: db.Collection("reviews"),
	}
}

func (s *MongoReviewStore) CreateReview(ctx context.Context, review *models.Review) error {
	review.CreatedAt = time.Now()
	review.UpdatedAt = time.Now()

	res, err := s.col.InsertOne(ctx, review)
	if err != nil {
		return err
	}
	review.ID = res.InsertedID.(primitive.ObjectID)
	return nil
}

func (s *MongoReviewStore) GetReviewsByItem(ctx context.Context, itemID int) ([]*models.Review, error) {
	filter := bson.M{"item_id": itemID}
	cursor, err := s.col.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var reviews []*models.Review
	if err = cursor.All(ctx, &reviews); err != nil {
		return nil, err
	}
	if reviews == nil {
		reviews = make([]*models.Review, 0)
	}
	return reviews, nil
}

func (s *MongoReviewStore) GetReviewByID(ctx context.Context, reviewID string) (*models.Review, error) {
	objID, err := primitive.ObjectIDFromHex(reviewID)
	if err != nil {
		return nil, errors.New("invalid review id")
	}

	var review models.Review
	err = s.col.FindOne(ctx, bson.M{"_id": objID}).Decode(&review)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &review, nil
}

func (s *MongoReviewStore) UpdateReview(ctx context.Context, reviewID string, update *models.Review) error {
	objID, err := primitive.ObjectIDFromHex(reviewID)
	if err != nil {
		return errors.New("invalid review id")
	}

	updateDoc := bson.M{
		"$set": bson.M{
			"rating":     update.Rating,
			"text":       update.Text,
			"pros":       update.Pros,
			"cons":       update.Cons,
			"updated_at": time.Now(),
		},
	}

	res, err := s.col.UpdateOne(ctx, bson.M{"_id": objID}, updateDoc)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return errors.New("review not found")
	}
	return nil
}

func (s *MongoReviewStore) DeleteReview(ctx context.Context, reviewID string) error {
	objID, err := primitive.ObjectIDFromHex(reviewID)
	if err != nil {
		return errors.New("invalid review id")
	}

	res, err := s.col.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return errors.New("review not found")
	}
	return nil
}
