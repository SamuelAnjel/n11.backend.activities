package models

const (
	VISTA = iota
	CORRIENTE
	OTRA
)

type AccountDetails struct {
	Name          string
	Identity      string
	Email         string
	Type          int
	Bank          string
	AccountNumber string
}

type Activity struct {
	Id             primitive.Id
	Name           string
	Description    string
	AccountDetails AccountDetails
	Items          []Item
}

type Item struct {
	Name        string
	Description string
	Price       int
	Discount    int
}
