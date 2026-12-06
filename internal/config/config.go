package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DbUrl string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func Read() (*Config, error){
	var config Config
	path, err := getConfigFilePath()
	if err != nil {
		fmt.Printf("Error getting home directory, %s", err)
		return nil, err
	}
	jsonBytes, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("Error read config file %s", err)
		return nil, err
	}

	err = json.Unmarshal(jsonBytes, &config)
	if err != nil {
		fmt.Printf("Error desrializing config file, %s", err)
		return nil, err
	}

	return &config, nil
}

func(cfg *Config) SetUser(currentUserName string) error{
	cfg.CurrentUserName = currentUserName
	jsonString, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	path, err := getConfigFilePath()
	if err != nil {
		return err
	}
	
	return os.WriteFile(path, append(jsonString, '\n'), 0644)

}

func getConfigFilePath() (string, error) { 
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	
	return fmt.Sprintf("%s/%s", strings.TrimRight(homeDir, "/"), configFileName), nil
}