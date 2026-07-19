package main

import (
	"fmt"

	"server/main.go/presentation"
	"server/main.go/setting_utils"
)

func main() {
	app := presentation.NewApp()

	err := app.Listen(setting_utils.Cfg.URL)
	if err != nil {
		panic(fmt.Errorf("failed to start server: %w", err))
	}
}
