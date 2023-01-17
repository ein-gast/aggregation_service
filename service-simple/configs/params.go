package configs

import (
	"log"

	"github.com/spf13/viper"
)

type Params struct {
	APP_ENV        string
	BIND_ADDR      string
	BIND_PORT      string
	MYSQL_HOST     string
	MYSQL_PORT     string
	MYSQL_DATABASE string
	MYSQL_USER     string
	MYSQL_PASSWORD string
}

func LoadParams() Params {
	log.Println("Загружаем окружение")
	viper.SetDefault("APP_ENV", "production")
	viper.SetDefault("BIND_ADDR", "127.0.0.1")
	viper.SetDefault("BIND_PORT", "8080")
	viper.SetDefault("MYSQL_HOST", "127.0.0.1")
	viper.SetDefault("MYSQL_PORT", "3306")
	viper.SetDefault("MYSQL_DATABASE", "test")
	viper.SetDefault("MYSQL_USER", "test")
	viper.SetDefault("MYSQL_PASSWORD", "test")

	viper.BindEnv("APP_ENV")
	viper.BindEnv("BIND_ADDR")
	viper.BindEnv("BIND_PORT")
	viper.BindEnv("MYSQL_HOST")
	viper.BindEnv("MYSQL_PORT")
	viper.BindEnv("MYSQL_DATABASE")
	viper.BindEnv("MYSQL_USER")
	viper.BindEnv("MYSQL_PASSWORD")
	viper.AutomaticEnv()

	params := Params{}
	params.APP_ENV = viper.GetString("APP_ENV")
	params.BIND_ADDR = viper.GetString("BIND_ADDR")
	params.BIND_PORT = viper.GetString("BIND_PORT")
	params.MYSQL_HOST = viper.GetString("MYSQL_HOST")
	params.MYSQL_PORT = viper.GetString("MYSQL_PORT")
	params.MYSQL_DATABASE = viper.GetString("MYSQL_DATABASE")
	params.MYSQL_USER = viper.GetString("MYSQL_USER")
	params.MYSQL_PASSWORD = viper.GetString("MYSQL_PASSWORD")
	return params
}
