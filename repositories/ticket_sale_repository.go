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

const TicketCollection = "activity_tickets"

type TicketSaleRepository struct {
	client *mongo.Client
}

func (r TicketSaleRepository) Save(ticket models.Ticket) (models.Ticket, error) {
	coll := r.client.Database(DB).Collection(TicketCollection)
	var savedTicket models.Ticket
	result, err := coll.InsertOne(context.TODO(), ticket)
	if err != nil {
		return savedTicket, err
	}
	filter := bson.M{"_id": result.InsertedID.(primitive.ObjectID)}
	if err := coll.FindOne(context.TODO(), filter).Decode(&savedTicket); err != nil {
		return savedTicket, err
	}
	return savedTicket, nil
}

func (r TicketSaleRepository) FindAll(criteria *criteria.Criteria) (*[]models.Ticket, error) {
	filter, opts := criteria.ToBson()
	fmt.Println(filter)
	coll := r.client.Database(DB).Collection(TicketCollection)
	cursor, err := coll.Find(context.TODO(), filter, opts)
	if err != nil {
		return nil, err
	}
	tickets := make([]models.Ticket, 0)
	err = cursor.All(context.TODO(), &tickets)
	return &tickets, err
}

func (r TicketSaleRepository) Update(ticket models.Ticket) error {
	coll := r.client.Database(DB).Collection(TicketCollection)
	filter := bson.M{"_id": ticket.Id}
	update := bson.D{{
		"$set", bson.M{
			"name":           ticket.Name,
			"deleted":        ticket.Deleted,
			"description":    ticket.Description,
			"total":          ticket.Total,
			"payed":          ticket.Payed,
			"lodge":          ticket.Lodge,
			"updatedAt":      ticket.UpdatedAt,
			"paymentDate":    ticket.PaymentDate,
			"paymentMethods": ticket.PaymentMethods,
			"closed":         ticket.Closed,
		},
	}}
	_, err := coll.UpdateOne(context.TODO(), filter, update)
	return err
}

func (r TicketSaleRepository) Delete(id primitive.ObjectID) error {
	coll := r.client.Database(DB).Collection(TicketCollection)
	_, err := coll.DeleteOne(context.TODO(), bson.M{"_id": id})
	return err
}

func NewTicketSaleRepository(client *mongo.Client) *TicketSaleRepository {
	return &TicketSaleRepository{client}
}
