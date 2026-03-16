package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/example/mpv-platform/internal/api"
	"github.com/example/mpv-platform/internal/config"
	"github.com/example/mpv-platform/internal/device"
	"github.com/example/mpv-platform/internal/ingest"
	"github.com/example/mpv-platform/internal/pipeline"
	"github.com/example/mpv-platform/internal/rule"
)

func main() {
	cfg := config.Load()
	log.Printf("starting mpv platform http=%s tcp=%s workers=%d queue=%d", cfg.HTTPAddr, cfg.TCPAddr, cfg.WorkerCount, cfg.QueueSize)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	hub := device.NewHub(128)
	engine := rule.NewEngine([]rule.Rule{
		{ID: "default_temp_high", Metric: "temp", Operator: rule.OpGT, Threshold: 80, Message: "temperature too high"},
	})
	pl := pipeline.New(cfg.QueueSize, cfg.WorkerCount, hub, engine)
	pl.Start(ctx)

	tcpServer := ingest.NewTCPServer(cfg.TCPAddr, cfg.MaxLineBytes, cfg.ReadTimeout, pl, hub)
	if err := tcpServer.Start(ctx); err != nil {
		log.Fatalf("tcp start failed: %v", err)
	}

	apiServer := api.New(cfg.HTTPAddr, cfg.ReadTimeout, cfg.WriteTimeout, hub, engine)
	errCh := make(chan error, 1)
	go func() {
		if err := apiServer.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		log.Printf("received signal: %s", sig)
	case err := <-errCh:
		log.Printf("server error: %v", err)
	}

	cancel()
	tcpServer.Stop()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.ShutdownGrace)
	defer shutdownCancel()
	if err := apiServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("http shutdown error: %v", err)
	}

	pl.Stop()
	log.Printf("mpv platform exited")
	// allow logs flush in constrained runtime
	time.Sleep(100 * time.Millisecond)
}
