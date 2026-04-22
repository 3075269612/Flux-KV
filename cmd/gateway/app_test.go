package main

import (
	"net/http"
	"testing"
)

func TestResolvedGatewayPortUsesGatewayPortWhenPresent(t *testing.T) {
	if got := resolvedGatewayPort(8080, 50052); got != 8080 {
		t.Fatalf("expected gateway port 8080, got %d", got)
	}
}

func TestResolvedGatewayPortFallsBackToServerPort(t *testing.T) {
	if got := resolvedGatewayPort(0, 50052); got != 50052 {
		t.Fatalf("expected fallback server port 50052, got %d", got)
	}
}

func TestNewHTTPServer(t *testing.T) {
	srv := newHTTPServer(":8080", http.NewServeMux())
	if srv.Addr != ":8080" {
		t.Fatalf("expected addr :8080, got %s", srv.Addr)
	}
	if srv.Handler == nil {
		t.Fatal("expected handler to be set")
	}
}
