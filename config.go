package main

import (
	"encoding/json"
	"os"
)

type Config struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	LogFile  string `json:"log_file"`
	Timeout  int    `json:"timeout_seconds"`
	MaxConns int    `json:"max_connections"`
}

func LoadConfig(path string) (*Config, error) {
	cfg := Config{}
	data, err := os.ReadFile("./config.json")
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
