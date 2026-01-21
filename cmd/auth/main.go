package main

import (
	"alice/internal/auth"
	"os"
)

func main() {
	if err := auth.Exec(); err != nil {
		os.Exit(1)
	}
}
