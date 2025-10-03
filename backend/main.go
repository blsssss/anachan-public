package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"backend-v1/internal/config"
	genctrl "backend-v1/internal/controllers/generate"
	"backend-v1/internal/logger"
	"backend-v1/internal/services/divide"
	"backend-v1/internal/services/local"
	"backend-v1/internal/services/merge"
	"backend-v1/internal/services/remote"
)

func main() {
	cfg := config.Load()
	lg := logger.New()

	// Инициализация сервисов
	divideSvc := divide.NewService()
	localSvc := local.NewService(cfg)
	remoteSvc := remote.NewService(cfg)
	mergeSvc := merge.NewService()

	// Контроллер (передаем лимит размера тела из конфигурации)
	handler := genctrl.New(divideSvc, localSvc, remoteSvc, mergeSvc, lg, cfg.MaxBodyBytes)

	// Основной mux
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.Handle("/generate", handler)

	// Оборачиваем в middleware: CORS -> логгер -> mux
	var root http.Handler = mux
	root = withCORS(root)
	root = withLogging(lg, root)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           root,
		ReadTimeout:       cfg.ReadTimeout,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		ErrorLog:          log.Default(),
		BaseContext: func(netListener net.Listener) context.Context {
			return context.Background()
		},
	}

	// Канал для сигналов завершения
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		lg.Info("server starting", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			lg.Error("server failed", "err", err)
		}
	}()

	<-stop
	lg.Info("shutdown initiated")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		lg.Error("graceful shutdown failed", "err", err)
	}
	lg.Info("server stopped")
}

// withCORS добавляет простую CORS поддержку для разработки.
// Для продакшена заменить * на список доверенных источников.
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		// Разрешаем только POST для /generate — можно добавить проверку здесь при необходимости
		next.ServeHTTP(w, r)
	})
}

// withLogging логирует начало и окончание запроса.
func withLogging(lg *logger.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		lw := &loggingResponseWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(lw, r)
		lg.Info("http request", "method", r.Method, "path", r.URL.Path, "status", lw.status, "dur", time.Since(start).String())
	})
}

type loggingResponseWriter struct {
	http.ResponseWriter
	status int
}

func (lw *loggingResponseWriter) WriteHeader(code int) {
	lw.status = code
	lw.ResponseWriter.WriteHeader(code)
}
