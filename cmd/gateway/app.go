package main

import "net/http"

func resolvedGatewayPort(gatewayPort, serverPort int) int {
	if gatewayPort != 0 {
		return gatewayPort
	}
	return serverPort
}

func newHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:    addr,
		Handler: handler,
	}
}
