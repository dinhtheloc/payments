package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// tạo logger ghi log dạng text có cấu trúc ra stdout
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	// đăng ký route
	mux := http.NewServeMux()
	// ghi log địa chỉ cho client
	// các method khác GET sẽ tự nhận 405
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		logger.Info("health check", "remote", r.RemoteAddr)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}` + "\n"))
	})

	// cấu hình server
	srv := &http.Server{
		Addr:    ":8081",
		Handler: mux,
		// ngắt các kết nối gửi header quá chậm
		ReadHeaderTimeout: 5 * time.Second,
	}

	// tạo 1 ctx sẽ bị hủy khi process nhận ctrl + c hoặc SIGTERM ( tín hiệu mà docker /kubernetes gửi khi dừng container)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Chạy server trong goroutine
	go func() {
		logger.Info("wallet service listening", "addr", srv.Addr)
		// ListenAndServe là lời gọi chặn, vậy nên phải chạy trong goroutine.
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	// chờ tín hiệu
	<-ctx.Done()
	logger.Info("shutting down gracefully")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// tắt an toàn
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown failed", "err", err)
	}

	logger.Info("server stopped")

}
