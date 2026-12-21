package system

import (
	"alice/internal/pkg/middleware"
	"alice/internal/system/config"
	"alice/internal/system/router"
	"alice/internal/system/svc"
	"alice/pkg/conf"
	"alice/pkg/logger"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
)

var configFile string

func Exec() error {
	cmd := &cobra.Command{
		Use:          "alice",
		Short:        "A good Go practical project",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return run()
		},
	}
	cmd.PersistentFlags().StringVarP(&configFile, "config", "c", "config/alice.yaml", "The path to the configuration file. Empty string for no configuration file.")

	return cmd.Execute()
}

func run() error {
	var cfg config.Config
	conf.MustLoad(configFile, &cfg)
	logger.Setup(cfg.Logger)

	engine := gin.New()
	engine.Use(
		gin.Recovery(),
		middleware.Logger(),
		middleware.NoCache,
		middleware.Cors,
		middleware.Secure,
		middleware.RequestId(),
	)
	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.Application.Host, cfg.Application.Port),
		Handler: engine,
	}
	if err := router.RegisterHandler(engine, svc.MustNewServiceContext(cfg)); err != nil {
		return err
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil {
			slog.Error("Failed to listenAndServe", "err", err)
			return
		}
	}()

	slog.Info("server starting...", "addr", srv.Addr)
	// 等待中断信号以优雅地关闭服务器
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	slog.Info("server shutdown...")

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("server shutdown", "err", err)
		return err
	}

	return nil
}
