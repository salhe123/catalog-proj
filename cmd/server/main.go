package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"cloud.google.com/go/spanner"
	"google.golang.org/api/option"
	"google.golang.org/grpc"

	pb "github.com/user/catalog-proj/gen/product/v1"
	"github.com/user/catalog-proj/internal/services"
)

func main() {
	ctx := context.Background()

	// Configuration
	project := envOrDefault("SPANNER_PROJECT", "test-project")
	instance := envOrDefault("SPANNER_INSTANCE", "test-instance")
	database := envOrDefault("SPANNER_DATABASE", "catalog")
	port := envOrDefault("GRPC_PORT", "50051")
	emulatorHost := os.Getenv("SPANNER_EMULATOR_HOST")

	db := fmt.Sprintf("projects/%s/instances/%s/databases/%s", project, instance, database)

	// Create Spanner client
	var opts []option.ClientOption
	if emulatorHost != "" {
		log.Printf("Using Spanner emulator at %s", emulatorHost)
	}

	client, err := spanner.NewClient(ctx, db, opts...)
	if err != nil {
		log.Fatalf("Failed to create Spanner client: %v", err)
	}
	defer client.Close()

	container := services.NewContainer(client)

	// Start gRPC server smoothly with graceful shutdown
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("Failed to listen on port %s: %v", port, err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterProductServiceServer(grpcServer, container.GRPCHandler)

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("Shutting down gRPC server...")
		grpcServer.GracefulStop()
	}()

	log.Printf("gRPC server listening on :%s", port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

func envOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
