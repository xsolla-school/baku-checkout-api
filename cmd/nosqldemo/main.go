package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer client.Disconnect(context.Background())

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("ping: %v", err)
	}
	fmt.Println("connected to mongodb://localhost:27017")

	items := client.Database("checkout").Collection("items")

	res, err := items.InsertOne(ctx, bson.M{
		"name":       "NoSQL demo item",
		"price":      2500,
		"stock":      10,
		"created_at": time.Now(),
	})

	if err != nil {
		log.Fatalf("insert: %v", err)
	}
	
	id := res.InsertedID.(bson.ObjectID)
	fmt.Printf("create: inserted item %s\n", id.Hex())

	printItem := func() {
		var got bson.M
		if err := items.FindOne(ctx, bson.M{"_id": id}).Decode(&got); err != nil {
			log.Fatalf("retrieve: %v", err)
		}
		j, _ := json.MarshalIndent(got, "", "  ")
		fmt.Printf("retrieve: %s\n", j)
	}
	printItem()

	if _, err := items.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": bson.M{"price": 3000}}); err != nil {
		log.Fatalf("update: %v", err)
	}
	fmt.Println("update: price set to 3000")
	printItem()

	del, err := items.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		log.Fatalf("delete: %v", err)
	}
	fmt.Printf("delete: removed %d document(s)\n", del.DeletedCount)

	var gone bson.M
	err = items.FindOne(ctx, bson.M{"_id": id}).Decode(&gone)
	fmt.Printf("retrieve after delete: not found = %v\n", err == mongo.ErrNoDocuments)
}
