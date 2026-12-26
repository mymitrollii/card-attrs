package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"google.golang.org/grpc"

	corev1 "example.com/card-attrs/proto/core/v1"
)

func setting(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func positive(name, fallback string) int {
	n, err := strconv.Atoi(setting(name, fallback))
	if err != nil || n < 1 {
		log.Fatalf("%s must be a positive integer", name)
	}
	return n
}

func main() {
	dir := setting("SNAPSHOT_DIR", "/data/snapshots")
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Fatal(err)
	}
	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(context.Background(), "tcp", setting("CORE_LISTEN", ":9090"))
	if err != nil {
		log.Fatal(err)
	}
	grpcServer := grpc.NewServer()
	corev1.RegisterCoreServer(grpcServer, newServer(dir, positive("PARTITIONS", "8"), positive("SNAPSHOT_KEEP", "2")))
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, os.Interrupt)
	go func() { <-stop; grpcServer.GracefulStop() }()
	err = grpcServer.Serve(listener)
	signal.Stop(stop)
	if err != nil {
		log.Fatal(err)
	}
}
