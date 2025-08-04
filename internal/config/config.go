package config

import (
	"encoding/base64"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	PSQLSource   string `mapstructure:"PSQL_SOURCE" validate:"required"`
	Port         string `mapstructure:"PORT" validate:"required"`
	S3BucketName string `mapstructure:"S3_BUCKET_NAME" validate:"required"`
	AccessSecret []byte `validate:"required"`
}

func LoadConfig() *Config {
	godotenv.Load(".env")
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		panic(err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		panic(err)
	}
	accessTokenBytes, err := base64.URLEncoding.DecodeString(viper.GetString("ACCESS_SECRET"))
	if err != nil {
		panic("failed to decode ACCESS_SECRET")
	}
	cfg.AccessSecret = accessTokenBytes

	validate := validator.New()
	if err := validate.Struct(cfg); err != nil {
		panic("config validation failed: " + err.Error())
	}

	if len(cfg.AccessSecret) != 32 {
		panic("ACCESS_SECRET must be 32 bytes long")
	}

	return &cfg
}
