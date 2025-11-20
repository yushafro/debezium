package main

import (
	"debezium_client/internal/config"
	"debezium_client/pkg/flagutil"
	"debezium_client/pkg/postgres"
	"flag"
)

type env struct {
	app *config.Config
	pg  *postgres.Config
}

func initEnv() *env {
	var paths flagutil.ListFlagValue
	flag.Var(&paths, "env-file", "path to env file (can be more than 1 path)")
	flag.Parse()

	env := new(env)
	for _, path := range paths {
		switch path {
		case "config/.env", "config/local.env":
			cfg, err := config.ParseConfig[config.Config](path)
			if err != nil {
				panic("initEnv.ParseConfig.app" + err.Error())
			}

			env.app = cfg
		case "config/postgres.env", "config/postgres-local.env":
			cfg, err := config.ParseConfig[postgres.Config](path)
			if err != nil {
				panic("initEnv.ParseConfig.postgres" + err.Error())
			}

			env.pg = cfg
		}
	}

	return env
}
