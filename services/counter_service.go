package services

import "activities/repositories"

type CounterService struct {
	repo *repositories.CounterRepository
}

func NewCounterService(repo *repositories.CounterRepository) *CounterService {
	return &CounterService{repo}
}

func (s *CounterService) GetNextValue(activityId string) (int, error) {
	return s.repo.GetNextSequence(activityId)
}
