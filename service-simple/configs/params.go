package configs

import (
	"log"

	"github.com/spf13/viper"
)

var Params struct {
	APP_ENV        string
	BIND_ADDR      string
	BIND_PORT      string
	MYSQL_HOST     string
	MYSQL_PORT     string
	MYSQL_DATABASE string
	MYSQL_USER     string
	MYSQL_PASSWORD string
}

func Init() {
	log.Println("Загружаем окружение")
	viper.SetDefault("APP_ENV", "production")
	viper.SetDefault("BIND_ADDR", "127.0.0.1")
	viper.SetDefault("BIND_PORT", "8080")
	viper.SetDefault("MYSQL_HOST", "127.0.0.1")
	viper.SetDefault("MYSQL_PORT", "3306")
	viper.SetDefault("MYSQL_DATABASE", "test")
	viper.SetDefault("MYSQL_USER", "test")
	viper.SetDefault("MYSQL_PASSWORD", "test")

	viper.SetConfigName(".env")
	viper.AddConfigPath(".")
	viper.ReadInConfig()

	viper.BindEnv(
		"BIND_ADDR",
		"BIND_PORT",
		"MYSQL_HOST",
		"MYSQL_PORT",
		"MYSQL_DATABASE",
		"MYSQL_USER",
		"MYSQL_PASSWORD",
	)
	viper.AutomaticEnv()

	Params.APP_ENV = viper.GetString("APP_ENV")
	Params.BIND_ADDR = viper.GetString("BIND_ADDR")
	Params.BIND_PORT = viper.GetString("BIND_PORT")
	Params.MYSQL_HOST = viper.GetString("MYSQL_HOST")
	Params.MYSQL_PORT = viper.GetString("MYSQL_PORT")
	Params.MYSQL_DATABASE = viper.GetString("MYSQL_DATABASE")
	Params.MYSQL_USER = viper.GetString("MYSQL_USER")
	Params.MYSQL_PASSWORD = viper.GetString("MYSQL_PASSWORD")
}
