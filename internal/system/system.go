package system

import (
	"alice/internal/pkg/middleware"
	"alice/internal/pkg/model"
	"alice/internal/system/config"
	"alice/internal/system/repo"
	"alice/internal/system/router"
	"alice/internal/system/service"
	"alice/internal/system/svc"
	"alice/pkg/auth"
	"alice/pkg/conf"
	"alice/pkg/db"
	"alice/pkg/logger"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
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
	if err := conf.Load(configFile, &cfg); err != nil {
		return err
	}
	if err := logger.Setup(cfg.Logger); err != nil {
		return err
	}
	if cfg.Application.Mode == config.DevMode {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}
	database, err := db.New(cfg.Database)
	if err != nil {
		return err
	}
	sqlDB, err := database.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	if err := database.AutoMigrate(&model.User{}); err != nil {
		return err
	}

	repository := repo.New(database)
	appService := service.New(svc.MustNewServiceContext(cfg), repository)
	authorizer, err := auth.NewAuthz(database)
	if err != nil {
		return err
	}

	engine := gin.New()
	middleware.Setup(engine)
	router.RegisterHandler(engine, appService, middleware.Authn(cfg.JWT.Key), authorizer)

	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.Application.Host, cfg.Application.Port),
		Handler: engine,
	}
	srvErr := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			srvErr <- err
		}
	}()

	swaggerEnabled := gin.Mode() == gin.DebugMode
	slog.Info("server starting",
		"name", cfg.Application.Name,
		"config", configFile,
		"addr", srv.Addr,
		"mode", gin.Mode(),
		"database", cfg.Database.Driver,
		"swagger", swaggerEnabled,
	)
	if swaggerEnabled {
		slog.Info("swagger UI enabled", "url", fmt.Sprintf("http://%s/swagger/index.html", srv.Addr))
	}

	// 等待中断信号或监听失败
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	select {
	case err := <-srvErr:
		return fmt.Errorf("server listen error: %w", err)
	case <-quit:
	}

	slog.Info("server shutdown...")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("server shutdown", "error", err)
		return err
	}
	slog.Info("server stopped")

	return nil
}
