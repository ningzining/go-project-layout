package server

import (
	"apiserver/internal/system/router"
	"apiserver/internal/system/service"
	"apiserver/pkg/conf"
	"apiserver/pkg/rest"

	"apiserver/internal/config"

	"github.com/spf13/cobra"
)

var configFile string // 配置文件路径

func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		// 指定命令的名字，该名字会出现在帮助信息中
		Use:   "server",
		Short: "Start Http Server",
		// 命令出错时，不打印帮助信息。设置为 true 可以确保命令出错时一眼就能看到错误信息
		SilenceUsage: true,
		// 指定调用 cmd.Execute() 时，执行的 Run 函数
		RunE: func(cmd *cobra.Command, args []string) error {
			return run()
		},
	}
	cmd.PersistentFlags().StringVarP(&configFile, "config", "c", "config/config.yaml", "Start server with provided configuration file")

	return cmd
}

func run() error {
	var cfg config.Config
	conf.MustLoad(configFile, &cfg)
	ctx := service.MustNewServiceContext(cfg)
	srv := rest.MustNewServer(cfg.Application)
	router.Setup(srv.Engine(), ctx)
	srv.Startup()
	defer srv.Shutdown()
	return nil
}
