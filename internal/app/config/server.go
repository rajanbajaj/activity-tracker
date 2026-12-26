package config

import (
	"time"
)

type ServerConfig struct {
	Host    string
	Port    string
	Timeout time.Duration
}

func DefaultServerConfig() ServerConfig {
	return ServerConfig{
		Host:    "localhost",
		Port:    "8005",
		Timeout: time.Minute,
	}
}
