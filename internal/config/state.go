package config

import "github.com/StratosKyriazidis/gator/internal/database"

type State struct {
	Db  *database.Queries
	Cfg *Config
}
