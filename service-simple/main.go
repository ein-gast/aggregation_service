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

	flag.Usage = usage

	flag.Parse()
	switch flag.Arg(0) {
	case "wait-sql":
		database.WaitSQL()
	case "migrate":
		database.Migrate()
	case "fresh":
		database.Fresh()
	case "seed":
		database.Open()
		container.CreateDefault()
		database.Seed()
	case "serve":
		database.Open()
		container.CreateDefault()
		serve()
	case "wait-and-serve":
		database.WaitSQL()
		database.Open()
		container.CreateDefault()
		serve()
	default:
		flag.Usage()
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
	fmt.Fprintln(flag.CommandLine.Output(), "Приложение для нагрузочного тестирования сервиса агрегации.")
	fmt.Fprintln(flag.CommandLine.Output(), `
Изпользование:	service-simple <команда>

Команды:
	wait-sql        Ожидать появления соединения с SQL-сервером
	migrate         Создать таблицы в БД
	fresh           Пересоздать таблицы в БД
	seed            Заполнить справочник продуктов
	serve           Запустить сервер
	wait-and-serve  wait-sql + serve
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
