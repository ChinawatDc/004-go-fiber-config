package config

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	App    AppConfig
	Server ServerConfig
}

type AppConfig struct {
	Name  string
	Port  int
	Debug bool
}

type ServerConfig struct {
	Prefork bool
}

var Cfg *Config

func Load() {
	_ = godotenv.Load()

	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "dev"
	}

	log.Println("🔧 Loading config for env:", env)

	viper.SetConfigType("yaml")
	viper.SetConfigName(fmt.Sprintf("config.%s", env))
	viper.AddConfigPath("./configs")

	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("❌ failed to read config file: %v", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		log.Fatalf("❌ failed to unmarshal config: %v", err)
	}

	Cfg = &cfg
}
