package main

import (
	"context"
	"flag"
	"log"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	pb  "github.com/ashishnagargoje0/grpc-kafka-microservice/pkg/pb/user"
	"google.golang.org/grpc"
)

func main() {
	// Listen on :8080 for REST
	addr := flag.String("addr", ":8080", "http listen address")
	flag.Parse()

	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	mux := runtime.NewServeMux()

	// Connect gRPC-Gateway → gRPC server
	opts := []grpc.DialOption{grpc.WithInsecure()}
	err := pb.RegisterUserServiceHandlerFromEndpoint(ctx, mux, "localhost:50051", opts)
	if err != nil {
		log.Fatalf("failed to start gateway: %v", err)
	}

	log.Printf("Starting gRPC-Gateway on %s ...", *addr)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
