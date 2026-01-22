package server

import (
	"context"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"

	"otus/go-server-dialogs/config"
	"otus/go-server-dialogs/internal/handlers"
	"otus/go-server-dialogs/internal/services"
	"otus/go-server-dialogs/internal/transport"
	"otus/go-server-dialogs/middlewares"
)

type HttpServer struct {
	srv *http.Server
}

func NewServer(addr string) *HttpServer {
	return &HttpServer{
		srv: &http.Server{
			Addr: addr,
		},
	}
}

func (s *HttpServer) Start() error {
	log.Printf("Starting server on %s", s.srv.Addr)

	ctx := context.Background()

	env, err := config.EnvParse()
	if err != nil {
		log.Fatalf("Could not parse environment variables: %v", err)
	}

	logger, err := zap.NewDevelopment()
	if err != nil {
		log.Fatalf("failed to create logger: %v", err)
	}
	// Ensure buffered logs are flushed on exit (Start runs until server stops).
	defer func() { _ = logger.Sync() }()
	logger = logger.With(zap.String("service", "dialog-service"))

	defaultRouter := mux.NewRouter()
	defaultRouter.Handle("/metrics", promhttp.Handler()).Methods("GET")

	tarantoolRepo, err := transport.NewTarantoolRepository(
		ctx,
		env.Tarantool.Host,
		env.Tarantool.Port,
		env.Tarantool.User,
		env.Tarantool.Password,
		transport.GetTarantoolOpts(env.Tarantool.Timeout),
	)
	if err != nil {
		logger.Error("Error while creating Tarantool repository", zap.Error(err))
	}

	dialogService := services.NewDialogService(tarantoolRepo)
	dialogServiceWithMetrics := services.WrapDialogServiceWithMetrics(dialogService)
	dialogHandler := handlers.NewDialogHandler(dialogServiceWithMetrics, logger)

	r := defaultRouter.PathPrefix("/api").Subrouter()

	// // Dialog
	r.HandleFunc("/send", dialogHandler.SendDialog).Methods("POST")
	r.HandleFunc("/list", dialogHandler.ListDialog).Methods("POST")
	r.HandleFunc("/delete", dialogHandler.DeleteDialog).Methods("POST")

	// middlewares
	r.Use(middlewares.Logger)
	r.Use(middlewares.RequestIDMiddleware)

	s.srv.Handler = defaultRouter

	return s.srv.ListenAndServe()
}

func (s *HttpServer) Stop(ctx context.Context) error {
	log.Println("Stopping server...")
	return s.srv.Shutdown(ctx)
}
