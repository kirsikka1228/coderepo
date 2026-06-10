package task

import (
	"context"
	"fmt"
	"log"

	"gitua/internal/config"

	"github.com/hibiken/asynq"
)

// Server wraps the Asynq server for processing background tasks
type Server struct {
	server  *asynq.Server
	mux     *asynq.ServeMux
}

// NewServer creates an Asynq server backed by Redis
func NewServer() *Server {
	redisCfg := config.GlobalConfig.Redis
	addr := fmt.Sprintf("%s:%d", redisCfg.Host, redisCfg.Port)
	srv := asynq.NewServer(
		asynq.RedisClientOpt{Addr: addr, Password: redisCfg.Password, DB: redisCfg.DB},
		asynq.Config{Concurrency: 4},
	)
	return &Server{server: srv, mux: asynq.NewServeMux()}
}

// RegisterHandler registers a handler for the given task type
func (s *Server) RegisterHandler(taskType string, handler func(context.Context, *asynq.Task) error) {
	s.mux.HandleFunc(taskType, handler)
}

// Start begins processing tasks in a background goroutine
func (s *Server) Start() {
	log.Println("Asynq task server started")
	go func() {
		if err := s.server.Run(s.mux); err != nil {
			log.Fatalf("Asynq server error: %v", err)
		}
	}()
}


// RegisterAllHandlers wires all task handlers to the mux
func (s *Server) RegisterAllHandlers() {
	s.mux.HandleFunc(TypeOrphanCleanup, HandleOrphanCleanup)
	s.mux.HandleFunc(TypeRepoPurge, HandleRepoPurge)
	s.mux.HandleFunc(TypeSonarScan, HandleSonarScan)
	s.mux.HandleFunc("sonar:scan:timeout_check", HandleScanTimeoutCheck)
}

// Shutdown gracefully stops the server
func (s *Server) Shutdown() {
	s.server.Shutdown()
}
