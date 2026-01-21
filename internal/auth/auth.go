package auth

import (
	"alice/internal/auth/config"
	"alice/internal/auth/router"
	"alice/internal/auth/svc"
	"alice/pkg/conf"
	"alice/pkg/log"
	"alice/pkg/rest"
	"fmt"
	"os"
	"os/signal"

	"github.com/spf13/cobra"
)

var configFile string

func Exec() error {
	cmd := &cobra.Command{
		// 指定命令的名字，该名字会出现在帮助信息中
		Use: "alice",
		// 命令的简短描述
		Short: "A good Go practical project",
		// 命令的详细描述
		Long: `A good Go practical project`,
		// 命令出错时，不打印帮助信息。不需要打印帮助信息，设置为 true 可以保持命令出错时一眼就能看到错误信息
		SilenceUsage: true,
		// 指定调用 cmd.Execute() 时，执行的 Run 函数，函数执行失败会返回错误信息
		RunE: func(cmd *cobra.Command, args []string) error {
			return run()
		},
		// 这里设置命令运行时，不需要指定命令行参数
		Args: func(cmd *cobra.Command, args []string) error {
			for _, arg := range args {
				if len(arg) > 0 {
					return fmt.Errorf("%q does not take any arguments, got %q", cmd.CommandPath(), args)
				}
			}
			return nil
		},
	}
	// Cobra 支持持久性标志(PersistentFlag)，该标志可用于它所分配的命令以及该命令下的每个子命令
	cmd.PersistentFlags().StringVarP(&configFile, "config", "c", "etc/config.yaml", "The path to the configuration file. Empty string for no configuration file.")

	return cmd.Execute()
}

func run() error {
	var cfg config.Config
	conf.MustLoad(configFile, &cfg)
	log.Init(&cfg.Log)
	defer log.Sync()

	ctx := svc.MustNewServiceContext(cfg)
	srv := rest.NewServer(cfg.Application)
	router.RegisterHandler(srv, ctx)
	srv.Startup()
	log.Infof("server startup ...")
	defer srv.Shutdown()
	defer log.Infof("server exiting")

	// 等待中断信号以优雅地关闭服务器
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	log.Infof("server shutdown ...")

	return nil
}
