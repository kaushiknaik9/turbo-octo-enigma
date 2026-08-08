package config

import (
	"flag"
	"log"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type HttpServer struct {
	Host        string
	Timeout     time.Duration
	IdleTimeout time.Duration
}

type Config struct {
	AppName     string
	Env         string
	LoggerLevel string
	HttpServer
}

func LoadConfig() *Config {
	var configPath string
	configPath = os.Getenv("CONFIG_PATH")

	if configPath == "" {
		flags := flag.String("config", "config/config.yaml", "process config file")
		flag.Parse()
		configPath = *flags
	}

	_, err := os.Stat(configPath)
	if err != nil {
		log.Fatalf("file path does not exists: %v", err)
	}

	var cfg Config
	err = cleanenv.ReadConfig(configPath, &cfg)
	if err != nil {
		log.Fatalf("config file unreadable: %v", err)
	}

	return &cfg
}
