package config

import (
	"flag"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/kaushiknaik9/turbo-octo-enigma/internal/response"
)

type Config struct {
	AppName      string `yaml:"app_name" env-default:"turbo-octo-enigma"`
	Env          string `yaml:"env" env-default:"debug"`
	Logger_Level string `yaml:"logger_level"`
	Http_Server  `yaml:"http_server"`
	Backends     []string `yaml:"backends"`
}

type Http_Server struct {
	Host        string        `yaml:"host"`
	Timeout     time.Duration `yaml:"timeout"`
	IdleTimeout time.Duration `yaml:"idle_timeout"`
}

func ConfigLoad() *Config {
	configpath := os.Getenv("CONFIG_PATH")

	if configpath == "" {
		flags := flag.String("config", "configs/config.yaml", "path to config file")
		flag.Parse()
		configpath = *flags

	}
	_, err := os.Stat(configpath)
	response.Error_not_nil(err, "File not found")

	var cfg Config
	err = cleanenv.ReadConfig(configpath, &cfg)
	response.Error_not_nil(err, "Cant Read Config File")

	return &cfg
}
