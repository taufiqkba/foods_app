package main

import (
	"github.com/taufiqkba/foods_app/internal/config"
	"github.com/taufiqkba/foods_app/internal/infra/database"
)

func main() {
	err := config.LoadConfig("./config.yml")
	if err != nil {
		panic(err)
	}

	cfg := config.GetConfig()
	db, err := database.ConnnectPostgres(cfg.DB)
	if err != nil {
		panic(err)
	}

	_ = db
	// fmt.Printf("%+v\n", cfg)
}
