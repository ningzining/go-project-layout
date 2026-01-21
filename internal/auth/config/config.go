package config

import (
	"alice/internal/pkg/jwt"
	"alice/pkg/db"
	"alice/pkg/log"
	"alice/pkg/rest"
)

type Config struct {
	Application rest.Config
	Database    db.Options
	JWT         jwt.Options
	Log         log.Options
}
