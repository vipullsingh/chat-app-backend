package server

import (
	"context"
	"fmt"

	"chatapp/lib/logger"
)

type Booter interface {
	Initialize() error
	Run() error
	Shutdown() error
}

type Server struct {
	http Booter
	ctx  context.Context
}

func NewServer(ctx context.Context) (*Server, error) {
	return &Server{
		http: NewHttp(ctx),
		ctx:  ctx,
	}, nil
}

func mockExternalQueue(entry logger.LogEntry) error {
	// Simulate queue failure/success behavior
	fmt.Println("Sending log to external queue:", entry.Message)
	return nil // Return an error to simulate failure
}

func (s *Server) Initialize() {
	logger.InitLogger(mockExternalQueue, "logs.json")
	s.http.Initialize()
}

func (s *Server) Run() error {
	logger.Info(s.ctx, "starting server")
	return s.http.Run()
}

func (s *Server) Shutdown() {
	logger.Info(s.ctx, "shutting down server")
	s.http.Shutdown()
}
