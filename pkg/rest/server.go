package rest

import (
	"apiserver/pkg/host"
	"apiserver/pkg/rest/middleware"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/gin-gonic/gin"
)

type Server struct {
	Config Config
	engine *gin.Engine
	srv    *http.Server
}

func MustNewServer(c Config) *Server {
	server, err := NewServer(c)
	if err != nil {
		log.Fatalf("NewServer[%v] fail, err: %v", c, err)
	}
	return server
}

func NewServer(c Config) (*Server, error) {
	if c.Mode == ProdMode {
		gin.SetMode(gin.ReleaseMode)
	}
	engine := gin.New()
	// 安装中间件
	middleware.Setup(engine)

	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", c.Host, c.Port),
		Handler: engine,
	}

	return &Server{
		Config: c,
		engine: engine,
		srv:    srv,
	}, nil
}

func (s *Server) Engine() *gin.Engine {
	return s.engine
}

func (s *Server) RegisterRouter(router func(e *gin.Engine)) {
	router(s.engine)
}

func (s *Server) Startup() {
	go func() {
		if err := s.srv.ListenAndServe(); err != nil {
			log.Fatalf("ListenAndServe fail, error: %v", err)
			return
		}
	}()
	fmt.Println("Swagger run at:")
	fmt.Printf("-  Local:   http://localhost:%d/swagger/index.html \r\n", s.Config.Port)
	fmt.Printf("-  Network: %s://%s:%d/swagger/index.html \r\n", "http", host.GetLocalIp(), s.Config.Port)
	fmt.Printf("%s Enter Control + C Shutdown Server \r\n", time.Now().Format(time.DateTime))
	// 等待中断信号以优雅地关闭服务器（设置 5 秒的超时时间）
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	fmt.Printf("%s Shutdown Server ... \r\n", time.Now().Format(time.DateTime))

	if err := s.srv.Shutdown(ctx); err != nil {
		log.Fatal("Server Shutdown:", err)
	}
	fmt.Println("Server exiting")
}

func (s *Server) Shutdown() {
	if s.srv != nil {
		if err := s.srv.Shutdown(context.Background()); err != nil {
			log.Fatal("Server Shutdown: ", err)
		}
	}
}
