package main

import (
	"expero_service/configs"
	"expero_service/database"
	"expero_service/routes"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	configs.Init()
	// ctx := context.Background()

	flag.Parse()
	switch flag.Arg(0) {
	case "wait-sql":
		database.WaitSQL()
	case "migrate":
		database.Migrate()
	case "fresh":
		database.Fresh()
	case "seed":
		database.Connect()
		database.Seed()
	case "serve":
		database.Connect()
		log.Println(configs.Params)
		server := routes.NewChiRoutes()
		log.Println("Запускаем веб-сервер на " + extURL())
		err := http.ListenAndServe(bindAddr(), server)
		log.Fatal(err)
	default:
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Println(`
	Изпользование:

		service-simple wait-sql   Ожидать появления соединения с SQL-сервером
		service-simple migrate    Создать таблицы в БД
		service-simple fresh      Пересоздать таблицы в БД
		service-simple seed       Заполнить справочник продуктов
		service-simple serve      Запустить сервер
	`)
}

func bindAddr() string {
	return configs.Params.BIND_ADDR + ":" + configs.Params.BIND_PORT
}

func extURL() string {
	if configs.Params.BIND_ADDR == "" || configs.Params.BIND_ADDR == "0.0.0.0" {
		return "http://127.0.0.1:" + configs.Params.BIND_PORT
	} else {
		return "http://" + bindAddr()
	}
}
