package main

import (
    "context"
    "log"
    "net"
    "os"
    "os/signal"
    "syscall"

    "google.golang.org/grpc"
    "google.golang.org/grpc/reflection"

    "github.com/ashishnagargoje0/grpc-kafka-microservice/internal/config"
    "github.com/ashishnagargoje0/grpc-kafka-microservice/internal/handlers"
    "github.com/ashishnagargoje0/grpc-kafka-microservice/internal/kafka"
    "github.com/ashishnagargoje0/grpc-kafka-microservice/internal/models"
   pb "github.com/ashishnagargoje0/grpc-kafka-microservice/pkg/pb/user"
)



func main() {
	// Load configuration
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize Kafka producer
	producer, err := kafka.NewProducer(cfg.Kafka.Brokers, cfg.Kafka.Topics.UserEvents)
	if err != nil {
		log.Fatalf("Failed to create Kafka producer: %v", err)
	}
	defer producer.Close()

	// Initialize Kafka consumer
	consumer, err := kafka.NewConsumer(cfg.Kafka.Brokers, cfg.Kafka.Consumer.GroupID, []string{cfg.Kafka.Topics.UserEvents})
	if err != nil {
		log.Fatalf("Failed to create Kafka consumer: %v", err)
	}
	defer consumer.Close()

	// Register event handlers
	consumer.RegisterHandler(models.UserCreated, func(event models.UserEvent) error {
		log.Printf("User created event received: %+v", event)
		// Add your business logic here
		return nil
	})

	consumer.RegisterHandler(models.UserUpdated, func(event models.UserEvent) error {
		log.Printf("User updated event received: %+v", event)
		// Add your business logic here
		return nil
	})

	consumer.RegisterHandler(models.UserDeleted, func(event models.UserEvent) error {
		log.Printf("User deleted event received: %+v", event)
		// Add your business logic here
		return nil
	})

	// Start Kafka consumer in a separate goroutine
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		if err := consumer.Start(ctx); err != nil {
			log.Printf("Kafka consumer error: %v", err)
		}
	}()

	// Initialize gRPC server
	lis, err := net.Listen("tcp", cfg.Server.Host+":"+cfg.Server.Port)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	
	// Register services
	userHandler := handlers.NewUserHandler(producer)
	pb.RegisterUserServiceServer(grpcServer, userHandler)

	// Enable reflection for testing with tools like grpcurl
	reflection.Register(grpcServer)

	log.Printf("gRPC server listening on %s:%s", cfg.Server.Host, cfg.Server.Port)

	// Start gRPC server in a separate goroutine
	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Failed to serve: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Graceful shutdown
	cancel() // Stop Kafka consumer
	grpcServer.GracefulStop()
	log.Println("Server stopped")
}