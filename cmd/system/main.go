package main

import (
	"alice/internal/system"
	"os"
)

func main() {
	if err := system.Exec(); err != nil {
		os.Exit(1)
	}
}
