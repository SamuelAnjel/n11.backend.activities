package repositories

import (
	"context"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type CounterRepository struct {
	client *mongo.Client
}

func (r *CounterRepository) GetNextSequence(id string) (int, error) {
	coll := r.client.Database(DB).Collection("counter")
	filter := bson.M{"_id": id}
	update := bson.M{"$inc": bson.M{"sequence_value": 1}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After).SetUpsert(true)
	var result struct {
		SequenceValue int `bson:"sequence_value"`
	}

	err := coll.FindOneAndUpdate(context.TODO(), filter, update, opts).Decode(&result)
	if err != nil {
		return 0, err
	}

	return result.SequenceValue, nil
}

func NewCounterRepository(client *mongo.Client) *CounterRepository {
	return &CounterRepository{client}
}
