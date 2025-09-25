package config

import (
	"apiserver/pkg/database"
	"apiserver/pkg/rest"
)

type Config struct {
	Application rest.Config
	Database    database.Config
}
