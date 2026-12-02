package config

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
)

type Config struct {
	DB_URL string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func configPath() (string) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	return filepath.Join(homeDir, ".gatorconfig.json")
}

func Read() Config {
	filePath := configPath()
	fileData, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}

	var config Config
	json.Unmarshal(fileData, &config)

	return config
}

func (cfg *Config) SetUser(username string) {
	cfg.CurrentUserName = username
	configJson, err := json.Marshal(cfg)
	if err != nil {
		log.Fatal(err)
	}
	
	filePath := configPath()

	err = os.WriteFile(filePath, configJson, 0644)
	if err != nil {
		log.Fatal(err)
	}
}