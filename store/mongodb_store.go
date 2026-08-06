package store

import (
	"checkout-api/models"
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type MongoReviewStore struct {
	collection *mongo.Collection
}

func NewMongoReviewStore(db *mongo.Database) *MongoReviewStore {
	return &MongoReviewStore{
		collection: db.Collection("reviews"),
	}
}

func (s *MongoReviewStore) GetReviewByID(ctx context.Context, id string) (*models.Review, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("invalid review ID format")
	}
	var review models.Review
	filter := bson.M{"_id": objID}
	err = s.collection.FindOne(ctx, filter).Decode(&review)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("review not found")
		}
		return nil, err
	}

	return &review, nil
}

func (s *MongoReviewStore) CreateReview(ctx context.Context, review *models.Review) error {
	review.ID = primitive.NewObjectID()
	now := time.Now()
	review.CreatedAt = now
	review.UpdatedAt = now
	_, err := s.collection.InsertOne(ctx, review)
	if err != nil {
		return err
	}

	return nil
}

// UpdateReview modifies an existing review in the database
func (s *MongoReviewStore) UpdateReview(ctx context.Context, id string, updatedReview *models.Review) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid review ID format")
	}
	filter := bson.M{"_id": objID}
	update := bson.M{
		"$set": bson.M{
			"rating":     updatedReview.Rating,
			"title":      updatedReview.Title,
			"comment":    updatedReview.Comment,
			"tags":       updatedReview.Tags,
			"updated_at": time.Now(),
		},
	}
	result, err := s.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return errors.New("review not found")
	}

	return nil
}

func (s *MongoReviewStore) DeleteReview(ctx context.Context, id string) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid review ID format")
	}
	filter := bson.M{"_id": objID}
	result, err := s.collection.DeleteOne(ctx, filter)
	if err != nil {
		return err
	}
	if result.DeletedCount == 0 {
		return errors.New("review not found")
	}

	return nil
}
