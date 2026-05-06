package config

import (
	"encoding/json"
	"os"
)

type Config struct{
	DBURL string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"` 
}

func Read() (Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return Config{}, err
	}
	file, err := os.Open(homeDir + "/" + ".gatorconfig.json")
	if err != nil{
		return Config{}, err
	}
	defer file.Close()
	var cfg Config
	err = json.NewDecoder(file).Decode(&cfg)
	return cfg, err
}

func write(cfg Config) (error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	file, err := os.Create(homeDir + "/" + ".gatorconfig.json")
	if err != nil{
		return err
	}
	defer file.Close()
	err = json.NewEncoder(file).Encode(cfg)
	return err
}

func (c *Config) SetUser(username string) error {
	c.CurrentUserName = username
	return write(*c)
}