package config

import (
	"flag"
	"log"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type HttpServer struct {
	Host        string        `yaml:"host"`
	Timeout     time.Duration `yaml:"timeout"`
	IdleTimeout time.Duration `yaml:"idle_timeout"`
}

type RateLimit struct {
	Limit      int           `yaml:"limit"`
	Window     time.Duration `yaml:"window"`
	Capacity   float64       `yaml:"capacity"`
	Refil_Rate float64       `yaml:"refil_rate"`
	Leak_Rate  float64       `yaml:"leak_rate"`
}

type Config struct {
	AppName     string `yaml:"app_name"`
	Env         string `yaml:"env"`
	LoggerLevel string `yaml:"logger_level"`
	HttpServer  `yaml:"http_server"`
	RateLimit   `yaml:"rate_limit"`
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
