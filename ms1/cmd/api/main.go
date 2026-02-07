package main

import (
	"context"
	"fmt"
	"log"
	"ms1/internal/application/usecases"
	"ms1/internal/infrastructure/http"
	"ms1/internal/infrastructure/http/handlers"
	"ms1/internal/infrastructure/messaging"
	"ms1/internal/infrastructure/persistence"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @title Sistema de Gestión de Documentos API
// @version 1.0
// @description API REST para gestión, validación y firma de documentos fiscales con IGV (18%)
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:5000
// @BasePath /
// @schemes http

func main() {
	mongoURI := getEnv("MONGO_URI", "mongodb://localhost:27017")
	mongoDatabase := getEnv("MONGO_DATABASE", "documents_db")
	rabbitmqURI := getEnv("RABBITMQ_URI", "amqp://admin:admin123@localhost:5672/")
	serverPort := getEnv("SERVER_PORT", "5000")
	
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
	repository := persistence.NewMongoDBDocumentRepository(db)
	
	publisher, err := messaging.NewRabbitMQPublisher(rabbitmqConn)
	if err != nil {
		log.Fatalf("Failed to create publisher: %v", err)
	}
	defer publisher.Close()
	
	createUseCase := usecases.NewCreateDocumentUseCase(repository, publisher)
	getUseCase := usecases.NewGetDocumentUseCase(repository)
	listUseCase := usecases.NewListDocumentsUseCase(repository)
	updateUseCase := usecases.NewUpdateDocumentUseCase(repository)
	deleteUseCase := usecases.NewDeleteDocumentUseCase(repository)
	verifyUseCase := usecases.NewVerifyDocumentUseCase(repository)
	
	documentHandler := handlers.NewDocumentHandler(
		createUseCase,
		getUseCase,
		listUseCase,
		updateUseCase,
		deleteUseCase,
		verifyUseCase,
	)
	
	router := http.SetupRouter(documentHandler)
	
	router.Static("/docs", "./docs")
	url := ginSwagger.URL("/docs/swagger.json")
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, url))
	
	log.Printf("Server starting on port %s", serverPort)
	log.Printf("Swagger UI available at http://localhost:%s/swagger/index.html", serverPort)
	if err := router.Run(fmt.Sprintf(":%s", serverPort)); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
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
