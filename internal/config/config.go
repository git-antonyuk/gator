package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	DBUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func getConfigFilePath() (string, error) {
	const configFileName = ".gatorconfig.json"
	path, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	pathToConfig := fmt.Sprintf("%v/%v", path, configFileName)
	return pathToConfig, err
}

func readConfig(filePath string, config *Config) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	err = json.Unmarshal(data, &config)
	if err != nil {
		return err
	}
	return nil
}

func Read() (Config, error) {
	config := Config{}
	configPath, err := getConfigFilePath()
	if err != nil {
		return config, err
	}
	err = readConfig(configPath, &config)
	if err != nil {
		return config, err
	}
	return config, nil
}

func write(config *Config) error {
	const permissions = 0644

	jsonData, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	configPath, err := getConfigFilePath()
	if err != nil {
		return err
	}

	if err := os.WriteFile(configPath, jsonData, permissions); err != nil {
		return err
	}

	return nil
}

func WriteUserConfig(userName string, config *Config) error {
	config.CurrentUserName = userName
	if err := write(config); err != nil {
		return err
	}
	return nil
}
