package config

import "github.com/spf13/viper"

type Config struct {
	DBUrl string
	Port  string
}

func Load() Config {
	viper.SetConfigFile(".env")
	viper.ReadInConfig()

	return Config{
		DBUrl: viper.GetString("DB_URL"),
		Port:  viper.GetString("SERVER_PORT"),
	}
}