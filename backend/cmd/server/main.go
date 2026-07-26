package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	cryptov1 "grpcweb-demo/gen/crypto/v1"
	"grpcweb-demo/internal/config"
	"grpcweb-demo/internal/provider"
	"grpcweb-demo/internal/service"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	priceProvider := provider.NewCoinGeckoProvider(cfg)
	marketService := service.NewCryptoMarketService(priceProvider, cfg.Stream)

	cryptov1.RegisterCryptoMarketServiceServer(grpcServer, marketService)
	reflection.Register(grpcServer)

	log.Println("gRPC server listening on :50051")

	errCh := make(chan error, 1)
	go func() {
		errCh <- grpcServer.Serve(lis)
	}()

	select {
	case <-ctx.Done():
		log.Println("shutdown signal received, attempting graceful gRPC stop")

		gracefulDone := make(chan struct{})
		go func() {
			grpcServer.GracefulStop()
			close(gracefulDone)
		}()

		select {
		case <-gracefulDone:
			log.Println("gRPC server stopped gracefully")
		case <-time.After(8 * time.Second):
			log.Println("graceful shutdown timed out, forcing stop")
			grpcServer.Stop()
		}
	case err := <-errCh:
		if err != nil {
			log.Fatalf("failed to serve: %v", err)
		}
	}
}
