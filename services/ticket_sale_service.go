package services

import (
	"activities/models"
	"activities/repositories"
	criteria "github.com/turispro/go_criteria"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

type TicketSaleService struct {
	repo    *repositories.TicketSaleRepository
	counter *CounterService
}

func (s TicketSaleService) Create(ticket models.Ticket) (models.Ticket, error) {
	ticket.Id = primitive.NewObjectID()
	ticket.CreatedAt = time.Now()
	ticket.UpdatedAt = time.Now()
	count, err := s.counter.GetNextValue(ticket.ActivityId.String())
	if err != nil {
		return models.Ticket{}, err
	}
	ticket.Number = count
	if ticket.Payed {
		ticket.PaymentDate = time.Now()
	}
	return s.repo.Save(ticket)
}

func (s TicketSaleService) FindAll(id string, filter *criteria.Criteria) (*[]models.Ticket, error) {
	hexId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	filter.Filters = append(filter.Filters, criteria.Filter{
		Field:    "activityId",
		Operator: "eq",
		Value:    hexId,
	})
	return s.repo.FindAll(filter)
}

func (s TicketSaleService) Update(id string, ticket models.Ticket) error {
	hexId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	ticket.Id = hexId
	ticket.UpdatedAt = time.Now()
	if ticket.Payed {
		ticket.PaymentDate = time.Now()
	}
	return s.repo.Update(ticket)
}

func (s TicketSaleService) Delete(id string) error {
	hexId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	return s.repo.Delete(hexId)
}

func NewTicketSaleService(repo *repositories.TicketSaleRepository, counterService *CounterService) *TicketSaleService {
	return &TicketSaleService{repo, counterService}
}
