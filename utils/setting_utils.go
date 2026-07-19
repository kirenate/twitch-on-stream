package utils

import (
	"encoding/json"
	"io"
	"log"
	"os"
)

type Config struct {
	URL string `json:"url"`
}

var Cfg Config

func InitConfig() {
	f, err := os.Open("./.env.json")
	if err != nil {
		log.Fatal(err)
	}

	defer f.Close()
	configRaw, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}

	err = json.Unmarshal(configRaw, &Cfg)
	if err != nil {
		log.Fatal(err)
	}
}
