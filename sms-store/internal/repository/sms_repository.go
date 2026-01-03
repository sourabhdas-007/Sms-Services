package repository

import (
	"context"
	"log"
	"time"

	"github.com/sms-store/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type SmsRepository struct {
	collection *mongo.Collection
}

func NewSmsRepository(db *mongo.Database) *SmsRepository {
	collection := db.Collection("sms_messages")
	
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	
	indexModel := mongo.IndexModel{
		Keys: bson.D{{Key: "userId", Value: 1}},
	}
	
	_, err := collection.Indexes().CreateOne(ctx, indexModel)
	if err != nil {
		log.Printf("Warning: Failed to create index on userId: %v", err)
	}
	
	return &SmsRepository{
		collection: collection,
	}
}

func (r *SmsRepository) Save(ctx context.Context, message *model.SmsMessage) error {
	_, err := r.collection.InsertOne(ctx, message)
	if err != nil {
		log.Printf("Error saving SMS message: %v", err)
		return err
	}
	
	log.Printf("Successfully saved SMS message: messageId=%s, userId=%s", 
		message.MessageID, message.UserID)
	return nil
}

func (r *SmsRepository) FindByUserID(ctx context.Context, userID string) ([]model.SmsMessage, error) {
	filter := bson.M{"userId": userID}
	
	opts := options.Find().SetSort(bson.D{{Key: "timestamp", Value: -1}})
	
	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		log.Printf("Error finding messages for userId=%s: %v", userID, err)
		return nil, err
	}
	defer cursor.Close(ctx)
	
	var messages []model.SmsMessage
	if err = cursor.All(ctx, &messages); err != nil {
		log.Printf("Error decoding messages for userId=%s: %v", userID, err)
		return nil, err
	}
	
	log.Printf("Found %d messages for userId=%s", len(messages), userID)
	return messages, nil
}
func (r *SmsRepository) CountByUserID(ctx context.Context, userID string) (int64, error) {
	filter := bson.M{"userId": userID}
	count, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		log.Printf("Error counting messages for userId=%s: %v", userID, err)
		return 0, err
	}
	return count, nil
}
