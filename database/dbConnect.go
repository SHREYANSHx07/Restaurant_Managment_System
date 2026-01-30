package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func DBinstance() *mongo.Client {
	MongoDB := os.Getenv("MONGO_URL")
	if MongoDB == "" {
		// Default to MongoDB Atlas connection
		MongoDB = "mongodb+srv://shreyanshgupta066_db_user:L0gin%40db@cluster0.hddtyb5.mongodb.net/?appName=Cluster0"
	}
	fmt.Println("Connecting to MongoDB Atlas...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(MongoDB))
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}

	// Verify the connection
	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal("Failed to ping MongoDB:", err)
	}

	fmt.Println("Connected to MongoDB Atlas successfully!")
	return client
}

var Client *mongo.Client = DBinstance()

func OpenCollection(client *mongo.Client, collectionName string) *mongo.Collection {
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "restaurant"
	}
	var collection *mongo.Collection = client.Database(dbName).Collection(collectionName)
	return collection
}
