package main

import (
	"fmt"

	"github.com/taufiqkba/foods_app/internal/config"
)

func main() {
	err := config.LoadConfig("./config.yml")
	if err != nil {
		panic(err)
	}

	cfg := config.GetConfig()
	fmt.Printf("%+v\n", cfg)
}
