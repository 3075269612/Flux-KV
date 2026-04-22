package main

import (
	"Flux-KV/internal/config"
	"Flux-KV/internal/core"
	"Flux-KV/internal/service"
	"Flux-KV/pkg/discovery"
	"Flux-KV/pkg/logger"
	"Flux-KV/pkg/tracer"
	"context"
	"fmt"
	"net"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/spf13/viper"
	"go.uber.org/zap"
)

func main() {
	config.InitConfig()
	config.PrintConfig()

	logger.InitLogger()
	defer logger.Log.Sync()

	log := logger.Log

	jaegerEndpoint := viper.GetString("jaeger.endpoint")
	tp, err := tracer.InitTracer("kv-service", jaegerEndpoint)
	if err != nil {
		log.Error("❌ Failed to init tracer", zap.Error(err))
	}
	defer func() {
		if tp == nil {
			return
		}
		if err := tp.Shutdown(context.Background()); err != nil {
			log.Error("Error shutting down tracer provider", zap.Error(err))
		}
	}()

	cfg := config.GetConfig()

	db, err := core.NewMemDB(cfg)
	if err != nil {
		log.Fatal("❌ Failed to init MemDB", zap.Error(err))
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Error("Failed to close MemDB", zap.Error(err))
		}
	}()
	db.StartGC(time.Second)

	serverAddr := fmt.Sprintf(":%d", cfg.Server.Port)
	lis, err := net.Listen("tcp", serverAddr)
	if err != nil {
		log.Fatal("❌ Failed to listen", zap.String("addr", serverAddr), zap.Error(err))
	}
	defer lis.Close()

	grpcServer := newGRPCServer(service.NewKVService(db))

	serviceHost := config.GetServiceIP()
	serviceAddr := fmt.Sprintf("%s:%d", serviceHost, cfg.Server.Port)

	registry, err := discovery.NewRegistry(cfg.Etcd.Endpoints)
	if err != nil {
		log.Fatal("❌ Failed to connect to Etcd", zap.Error(err))
	}
	var closeRegistry sync.Once
	closeRegistryFn := func() {
		closeRegistry.Do(func() {
			registry.Close()
		})
	}
	defer closeRegistryFn()

	registerCtx, registerCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer registerCancel()

	serviceKey := serviceRegistrationKey(serviceAddr)
	if err := registry.Register(registerCtx, serviceKey, serviceAddr, 10); err != nil {
		log.Fatal("❌ Failed to register service", zap.String("key", serviceKey), zap.Error(err))
	}

	if cfg.Pprof.Enabled {
		pprofAddr := fmt.Sprintf("0.0.0.0:%d", cfg.Pprof.Port)
		go func() {
			log.Info("📈 Pprof Debug Server is running",
				zap.String("addr", fmt.Sprintf("http://localhost:%d/debug/pprof/", cfg.Pprof.Port)))
			if err := http.ListenAndServe(pprofAddr, nil); err != nil {
				log.Error("❌ Pprof Server failed", zap.Error(err))
			}
		}()
	}

	serveErrCh := make(chan error, 1)
	go func() {
		log.Info("✅ KV Server running", zap.String("addr", serviceAddr))
		serveErrCh <- grpcServer.Serve(lis)
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		log.Info("⚠️ Shutting down KV server...", zap.String("signal", sig.String()))
	case err := <-serveErrCh:
		if err != nil {
			log.Fatal("❌ gRPC server stopped unexpectedly", zap.Error(err))
		}
		return
	}

	closeRegistryFn()

	gracefulStopGRPC(grpcServer, 5*time.Second)

	log.Info("👋 KV Server exited properly")
}
