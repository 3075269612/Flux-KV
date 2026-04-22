package main

import (
	"Flux-KV/internal/config"
	"Flux-KV/internal/core"
	"Flux-KV/internal/service"
	"testing"
)

func TestServiceRegistrationKey(t *testing.T) {
	addr := "127.0.0.1:50052"
	want := "/services/kv-service/127.0.0.1:50052"
	if got := serviceRegistrationKey(addr); got != want {
		t.Fatalf("expected %s, got %s", want, got)
	}
}

func TestNewGRPCServer(t *testing.T) {
	db, err := core.NewMemDB(&config.Config{})
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}

	server := newGRPCServer(service.NewKVService(db))
	if server == nil {
		t.Fatal("expected grpc server")
	}

	server.Stop()
}
