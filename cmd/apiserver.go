package main

import (
	"apiserver/cmd/server"
	"errors"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	cmd := newRootCmd()
	cmd.AddCommand(server.NewCmd())
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	return &cobra.Command{
		// 指定命令的名字，该名字会出现在帮助信息中
		Use:   "apiserver",
		Short: "apiserver",
		Long:  "apiserver",
		// 命令出错时，不打印帮助信息。设置为 true 可以确保命令出错时一眼就能看到错误信息
		SilenceUsage: true,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				return errors.New("requires at least one arg")
			}
			return nil
		},
	}
}
