package main

import (
	"alice/internal/system"
	"os"
)

// @title Alice API
// @version 1.0
// @description Alice 系统接口文档
func main() {
	if err := system.Exec(); err != nil {
		os.Exit(1)
	}
}
