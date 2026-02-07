package main

import (
	"context"
	"log"
	"ms2/internal/application/usecases"
	"ms2/internal/domain/services"
	"ms2/internal/infrastructure/messaging"
	"ms2/internal/infrastructure/persistence"
	"os"
	"os/signal"
	"syscall"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	mongoURI := getEnv("MONGO_URI", "mongodb://localhost:27017")
	mongoDatabase := getEnv("MONGO_DATABASE", "documents_db")
	rabbitmqURI := getEnv("RABBITMQ_URI", "amqp://admin:admin123@localhost:5672/")
	privateKey := getEnv("PRIVATE_KEY", "default-private-key-change-in-production")
	
	mongoClient, err := connectMongoDB(mongoURI)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer mongoClient.Disconnect(context.Background())
	
	rabbitmqConn, err := connectRabbitMQ(rabbitmqURI)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer rabbitmqConn.Close()
	
	db := mongoClient.Database(mongoDatabase)
	repository := persistence.NewMongoDBRepository(db)
	
	validationService := services.NewValidationService()
	signatureService := services.NewSignatureService(privateKey)
	
	processUseCase := usecases.NewProcessDocumentUseCase(
		validationService,
		signatureService,
		repository,
	)
	
	consumer, err := messaging.NewRabbitMQConsumer(rabbitmqConn, processUseCase)
	if err != nil {
		log.Fatalf("Failed to create consumer: %v", err)
	}
	defer consumer.Close()
	
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	go func() {
		if err := consumer.Start(ctx); err != nil {
			log.Printf("Consumer stopped: %v", err)
		}
	}()
	
	log.Println("Worker started successfully")
	
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	
	log.Println("Shutting down worker...")
	cancel()
	time.Sleep(2 * time.Second)
}

func connectMongoDB(uri string) (*mongo.Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	
	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}
	
	return client, nil
}

func connectRabbitMQ(uri string) (*amqp.Connection, error) {
	var conn *amqp.Connection
	var err error
	
	for i := 0; i < 10; i++ {
		conn, err = amqp.Dial(uri)
		if err == nil {
			return conn, nil
		}
		
		log.Printf("Failed to connect to RabbitMQ, retrying in 5 seconds... (%d/10)", i+1)
		time.Sleep(5 * time.Second)
	}
	
	return nil, err
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
