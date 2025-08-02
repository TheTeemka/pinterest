package config

import (
	"encoding/base64"

	"github.com/spf13/viper"
)

type Config struct {
	PSQLSource   string `mapstructure:"PSQL_SOURCE"`
	Port         string `mapstructure:"PORT"`
	AccessSecret []byte
}

func LoadConfig() *Config {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		panic(err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		panic(err)
	}
	accessTokenBytes, err := base64.StdEncoding.DecodeString(viper.GetString("ACCESS_SECRET"))
	if err != nil {
		panic("failed to decode ACCESS_SECRET")
	}
	cfg.AccessSecret = accessTokenBytes

	if len(cfg.AccessSecret) != 32 {
		panic("ACCESS_SECRET must be 32 bytes long")
	}
	if cfg.PSQLSource == "" {
		panic("PSQL_SOURCE is required")
	}
	if cfg.Port == "" {
		panic("PORT is required")
	}
	return &cfg
}
