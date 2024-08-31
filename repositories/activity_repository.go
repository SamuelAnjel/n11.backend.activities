package repositories

import (
	"activities/models"
	"context"
	"fmt"
	criteria "github.com/turispro/go_criteria"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	DB         = "raffles"
	COLLECTION = "activities"
)

type ActivitiesRepository struct {
	client *mongo.Client
}

func (r *ActivitiesRepository) FindAll(criteria *criteria.Criteria) (*[]models.Activity, error) {
	coll := r.client.Database(DB).Collection(COLLECTION)
	criteria.FieldMap = map[string]string{
		"id": "_id",
	}
	criteria.Hydrators = map[string]func(value any) any{
		"id": func(id any) any {
			hexId, _ := primitive.ObjectIDFromHex(id.(string))
			return hexId
		},
	}
	filter, options := criteria.ToBson()
	fmt.Println(filter)
	cursor, err := coll.Find(context.TODO(), filter, options)
	if err != nil {
		return nil, err
	}
	activities := make([]models.Activity, 0)
	if err := cursor.All(context.TODO(), &activities); err != nil {
		return nil, err
	}
	return &activities, nil
}

func (r *ActivitiesRepository) Save(activity models.Activity) error {
	coll := r.client.Database(DB).Collection(COLLECTION)
	_, err := coll.InsertOne(context.TODO(), activity)
	return err
}

func (r *ActivitiesRepository) Update(activity models.Activity) error {
	filter := bson.M{"_id": activity.Id}
	coll := r.client.Database(DB).Collection(COLLECTION)
	update := bson.D{{
		"$set", bson.M{
			"name":           activity.Name,
			"updatedAt":      activity.UpdatedAt,
			"activityDate":   activity.ActivityDate,
			"description":    activity.Description,
			"accountDetails": activity.AccountDetails,
			"items":          activity.Items,
		},
	}}
	_, err := coll.UpdateOne(context.TODO(), filter, update)
	return err
}

func (r *ActivitiesRepository) Delete(id primitive.ObjectID) error {
	filter := bson.M{"_id": id}
	coll := r.client.Database(DB).Collection(COLLECTION)
	_, err := coll.DeleteOne(context.TODO(), filter)
	return err
}

func NewActivitiesRepository(db *mongo.Client) *ActivitiesRepository {
	return &ActivitiesRepository{db}
}
