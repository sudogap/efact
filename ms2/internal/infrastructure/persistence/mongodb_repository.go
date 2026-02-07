package persistence

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type MongoDBRepository struct {
	collection *mongo.Collection
}

func NewMongoDBRepository(db *mongo.Database) *MongoDBRepository {
	return &MongoDBRepository{
		collection: db.Collection("documents"),
	}
}

func (r *MongoDBRepository) MarkAsValid(ctx context.Context, uuid string, signature string) error {
	update := bson.M{
		"$set": bson.M{
			"validation.validated_at": time.Now(),
			"validation.signature":    signature,
			"validation.status":       "Válido",
		},
	}
	
	_, err := r.collection.UpdateOne(ctx, bson.M{"uuid": uuid}, update)
	return err
}

func (r *MongoDBRepository) MarkAsInvalid(ctx context.Context, uuid string) error {
	update := bson.M{
		"$set": bson.M{
			"validation.validated_at": time.Now(),
			"validation.status":       "Inválido",
		},
	}
	
	_, err := r.collection.UpdateOne(ctx, bson.M{"uuid": uuid}, update)
	return err
}
