package main

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/sms-store/internal/handler"
	"github.com/sms-store/internal/repository"
	"github.com/sms-store/internal/service"
	"github.com/sms-store/pkg/kafka"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	mongoURI       = "mongodb://mongodb:27017"
	mongoDB        = "sms_store"
	kafkaBrokers   = "kafka:29092"
	kafkaTopic     = "sms-events"
	kafkaGroupID   = "sms-store-consumer-group"
	httpPort       = ":8081"
)

func main() {
	log.Println("Starting SMS Store Service...")

	mongoClient, err := connectMongoDB()
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer func() {
		if err := mongoClient.Disconnect(context.Background()); err != nil {
			log.Printf("Error disconnecting from MongoDB: %v", err)
		}
	}()

	db := mongoClient.Database(mongoDB)
	log.Println("Connected to MongoDB successfully")

	smsRepository := repository.NewSmsRepository(db)
	smsService := service.NewSmsService(smsRepository)
	smsHandler := handler.NewSmsHandler(smsService)

	
	brokers := strings.Split(kafkaBrokers, ",")
	kafkaConsumer, err := kafka.NewConsumer(brokers, kafkaTopic, kafkaGroupID, smsService)
	if err != nil {
		log.Fatalf("Failed to create Kafka consumer: %v", err)
	}


	go kafkaConsumer.Start()
	log.Printf("Kafka consumer started: topic=%s, groupID=%s", kafkaTopic, kafkaGroupID)

	
	http.HandleFunc("/v1/user/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/messages") {
			smsHandler.GetUserMessages(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/health", smsHandler.Health)

	
	log.Printf("HTTP server starting on port %s", httpPort)
	if err := http.ListenAndServe(httpPort, nil); err != nil {
		log.Fatalf("Failed to start HTTP server: %v", err)
	}
}

func connectMongoDB() (*mongo.Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(mongoURI)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, err
	}

	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	return client, nil
}
