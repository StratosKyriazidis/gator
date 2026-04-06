package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	DBURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

const configFileName = ".gatorconfig.json"

func Read() (Config, error) {
	path, err := getConfigFilePath()
	if err != nil {
		return Config{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var config Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		return Config{}, err
	}
	return config, nil
}

func (c Config) SetUser(name string) error {
	c.CurrentUserName = name
	if err := write(c); err != nil {
		return err
	}
	return nil
}

func getConfigFilePath() (string, error) {
	homeLocation, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return homeLocation + "/" + configFileName, nil
}

func write(config Config) error {
	location, err := getConfigFilePath()
	if err != nil {
		return err
	}
	bytes, err := json.Marshal(config)
	if err != nil {
		return err
	}
	os.WriteFile(location, bytes, 0644)
	return nil
}
