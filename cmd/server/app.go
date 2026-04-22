package main

import (
	pb "Flux-KV/api/proto"
	"Flux-KV/internal/service"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
)

func serviceRegistrationKey(addr string) string {
	return "/services/kv-service/" + addr
}

func newGRPCServer(svc *service.KVService) *grpc.Server {
	server := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
	)
	pb.RegisterKVServiceServer(server, svc)
	return server
}

func gracefulStopGRPC(server *grpc.Server, timeout time.Duration) {
	stopped := make(chan struct{})
	go func() {
		server.GracefulStop()
		close(stopped)
	}()

	select {
	case <-stopped:
	case <-time.After(timeout):
		server.Stop()
	}
}
