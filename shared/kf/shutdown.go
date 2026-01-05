package kf

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type Handler struct {
	shutdownFuncs []func(ctx context.Context) error
	timeout       time.Duration
}

// NewHandler creates a new shutdown handler
func NewHandler(timeout time.Duration) *Handler {
	return &Handler{
		shutdownFuncs: make([]func(ctx context.Context) error, 0),
		timeout:       timeout,
	}
}

// AddShutdownFunc registers a function that accepts context (recommended)
func (h *Handler) AddShutdownFunc(fn func(ctx context.Context) error) {
	h.shutdownFuncs = append(h.shutdownFuncs, fn)
}

// Wait blocks until a shutdown signal is received
func (h *Handler) Wait() {
	sigChan := make(chan os.Signal, 1)

	signal.Notify(sigChan,
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGHUP,
		syscall.SIGQUIT,
	)

	sig := <-sigChan
	log.Printf("🔄 Received shutdown signal: %v", sig)

	signal.Stop(sigChan)
	close(sigChan)

	ctx, cancel := context.WithTimeout(context.Background(), h.timeout)
	defer cancel()

	h.executeShutdown(ctx)
	log.Println("👋 Application shutdown complete")
}

// executeShutdown runs all shutdown funcs (in reverse order)
func (h *Handler) executeShutdown(ctx context.Context) {
	done := make(chan struct{})

	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("❌ Panic during shutdown: %v", r)
			}
			close(done)
		}()

		for i := len(h.shutdownFuncs) - 1; i >= 0; i-- {
			fn := h.shutdownFuncs[i]
			if err := fn(ctx); err != nil {
				log.Printf("❌ Error in shutdown func %d: %v", i, err)
			}
		}
	}()

	select {
	case <-done:
		log.Println("✅ Graceful shutdown completed")
	case <-ctx.Done():
		log.Println("⏰ Shutdown timeout exceeded — forced exit")
	}
}

// Global panic catcher (optional)
func HandlePanic() {
	if r := recover(); r != nil {
		log.Printf("🔥 Panic occurred: %v", r)
	}
}
