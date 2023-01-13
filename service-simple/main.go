package main

import (
	"expero_service/configs"
	"expero_service/container"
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
		container.CreateDefault()
		database.Seed()
	case "serve":
		database.Connect()
		container.CreateDefault()
		serve()
	case "wait-and-serve":
		database.WaitSQL()
		database.Connect()
		container.CreateDefault()
		serve()
	default:
		usage()
		os.Exit(1)
	}
}

func serve() {
	server := routes.NewChiRoutes()
	log.Println("Запускаем веб-сервер на " + extURL())
	err := http.ListenAndServe(bindAddr(), server)
	log.Fatal(err)
}

func usage() {
	fmt.Println(`
	Изпользование:

		service-simple wait-sql        Ожидать появления соединения с SQL-сервером
		service-simple migrate         Создать таблицы в БД
		service-simple fresh           Пересоздать таблицы в БД
		service-simple seed            Заполнить справочник продуктов
		service-simple serve           Запустить сервер
		service-simple wait-and-serve  wait-sql + serve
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
