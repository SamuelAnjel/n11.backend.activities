package services

import (
	"activities/models"
	"activities/repositories"
	criteria "github.com/turispro/go_criteria"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

type ActivityService struct {
	repo *repositories.ActivitiesRepository
}

func (s ActivityService) FindAll(criteria *criteria.Criteria) (*[]models.Activity, error) {
	return s.repo.FindAll(criteria)
}

func (s ActivityService) Create(activity models.Activity) error {
	activity.Id = primitive.NewObjectID()
	activity.CreatedAt = time.Now()
	activity.UpdatedAt = time.Now()
	for i := range activity.Items {
		activity.Items[i].Id = primitive.NewObjectID()
	}
	return s.repo.Save(activity)
}

func (s ActivityService) Update(id string, activity models.Activity) error {
	hexId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	activity.Id = hexId
	activity.UpdatedAt = time.Now()
	return s.repo.Update(activity)
}

func (s ActivityService) Delete(id string) error {
	hexId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	return s.repo.Delete(hexId)
}

func NewActivityService(repo *repositories.ActivitiesRepository) *ActivityService {
	return &ActivityService{repo}
}
