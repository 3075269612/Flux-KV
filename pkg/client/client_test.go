package client

import (
	pb "Flux-KV/api/proto"
	"Flux-KV/pkg/consistent"
	"testing"
)

func TestClientRoutesSameKeyToSameNode(t *testing.T) {
	c := &Client{
		clients: map[string]pb.KVServiceClient{
			"node-a:50052": nil,
			"node-b:50052": nil,
		},
		addrs: []string{"node-a:50052", "node-b:50052"},
		ring:  consistent.New(20, nil),
	}
	c.ring.Add(c.addrs...)

	addr1, _, err := c.route("user:1001")
	if err != nil {
		t.Fatalf("first route failed: %v", err)
	}

	addr2, _, err := c.route("user:1001")
	if err != nil {
		t.Fatalf("second route failed: %v", err)
	}

	if addr1 != addr2 {
		t.Fatalf("expected stable routing for same key, got %s and %s", addr1, addr2)
	}
}

func TestClientRouteFallsBackAfterNodeRemoval(t *testing.T) {
	c := &Client{
		clients: map[string]pb.KVServiceClient{
			"node-a:50052": nil,
			"node-b:50052": nil,
		},
		addrs: []string{"node-a:50052", "node-b:50052"},
		ring:  consistent.New(20, nil),
	}
	c.ring.Add(c.addrs...)

	c.removeNode("node-a", "node-a:50052")

	addr, _, err := c.route("user:1001")
	if err != nil {
		t.Fatalf("route failed after node removal: %v", err)
	}

	if addr != "node-b:50052" {
		t.Fatalf("expected remaining node to receive traffic, got %s", addr)
	}
}
