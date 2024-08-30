package database

import (
	"context"
	"fmt"
	"log"
	"os"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var client *mongo.Client

func Start() (*mongo.Client, error) {
	fmt.Println("starting mongo")
	client, err := mongo.Connect(context.TODO(), options.Client().ApplyURI(os.Getenv("MONGO_URI")))
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	return client, err
}

func Close() (done chan any) {
	go func() {
		defer close(done)
		if err := client.Disconnect(context.TODO()); err != nil {
			log.Printf("error closing mongo conn")
		}
	}()
	return
}
