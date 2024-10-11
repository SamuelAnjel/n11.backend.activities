package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

const (
	VISTA = iota
	CORRIENTE
	OTRA
)

const (
	CASH = iota
	BANK_TRANSFER
	OTHER
)

type AccountDetails struct {
	Name          string `json:"name,omitempty" bson:"name"`
	Identity      string `json:"identity,omitempty" bson:"identity"`
	Email         string `json:"email,omitempty" bson:"email"`
	Type          int    `json:"type,omitempty" bson:"type"`
	Bank          string `json:"bank,omitempty" bson:"bank"`
	AccountNumber string `json:"accountNumber,omitempty" bson:"accountNumber"`
	//A raw json string with additional data
}

type Activity struct {
	Id             primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Name           string             `json:"name,omitempty" bson:"name"`
	Description    string             `json:"description,omitempty" bson:"description"`
	AccountDetails AccountDetails     `json:"accountDetails" bson:"accountDetails"`
	Items          []Item             `json:"items,omitempty" bson:"items"`
	CreatedAt      time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt      time.Time          `json:"UpdatedAt" bson:"updatedAt"`
	ActivityDate   time.Time          `json:"activityDate" bson:"activityDate"`
	Extras         string             `json:"extras,omitempty" bson:"extras"`
}

type Item struct {
	Id          primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Name        string             `json:"name,omitempty" bson:"name"`
	Description string             `json:"description,omitempty" bson:"description"`
	Price       int                `json:"price,omitempty" bson:"price"`
	Discount    int                `json:"discount,omitempty" bson:"discount"`
}

type Ticket struct {
	Id             primitive.ObjectID `json:"id,omitempty" bson:"_id"`
	Number         int                `json:"number" bson:"number"`
	Deleted        bool               `json:"deleted" bson:"deleted"`
	ActivityId     primitive.ObjectID `json:"activityId,omitempty" bson:"activityId"`
	ActivityName   string             `json:"activityName,omitempty" bson:"activityName"`
	Name           string             `json:"name,omitempty" bson:"name"`
	Description    []DescriptionItem  `json:"description,omitempty" bson:"description"`
	Total          int                `json:"total,omitempty" bson:"total"`
	Payed          bool               `json:"payed,omitempty" bson:"payed"`
	Lodge          string             `json:"lodge,omitempty" bson:"lodge"`
	CreatedAt      time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt      time.Time          `json:"updatedAt" bson:"updatedAt"`
	PaymentDate    time.Time          `json:"paymentDate" bson:"paymentDate"`
	Closed         bool               `json:"closed" bson:"closed"`
	PaymentMethods []int              `json:"paymentMethods" bson:"paymentMethods"`
}

type DescriptionItem struct {
	Qty          int  `json:"qty,omitempty" bson:"qty"`
	Item         Item `json:"item" bson:"item"`
	Subtotal     int  `json:"subtotal,omitempty" bson:"subtotal"`
	DeliveredQty int  `json:"deliveredQty,omitempty" bson:"deliveredQty"`
	Delivered    bool `json:"delivered,omitempty" bson:"delivered"`
}
