package rest

import (
	"alice/pkg/rest/middleware"
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Server struct {
	Config Config
	engine *gin.Engine
	srv    *http.Server
}

func NewServer(c Config) *Server {
	if c.Mode == ProdMode {
		gin.SetMode(gin.ReleaseMode)
	}
	engine := gin.New()
	middleware.Setup(engine)
	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", c.Host, c.Port),
		Handler: engine,
	}
	return &Server{
		Config: c,
		engine: engine,
		srv:    srv,
	}
}

func (s *Server) Engine() *gin.Engine {
	return s.engine
}

func (s *Server) RegisterRouter(router func(e *gin.Engine)) {
	router(s.engine)
}

func (s *Server) Startup() error {
	go func() {
		if err := s.srv.ListenAndServe(); err != nil {
			log.Fatalf("listenAndServe fail, error: %v", err)
			return
		}
	}()
	return nil
}

func (s *Server) Shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if s.srv != nil {
		if err := s.srv.Shutdown(ctx); err != nil {
			log.Fatal("server shutdown: ", err)
		}
	}
}
