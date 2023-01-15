package main

import (
	"expero_service/configs"
	"expero_service/container"
	"expero_service/database/connection"
	"expero_service/database/support"
	"expero_service/routes"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	configs.Init()

	flag.Usage = usage

	flag.Parse()
	switch flag.Arg(0) {
	case "wait-sql":
		connection.WaitSQL()
	case "migrate":
		support.Migrate()
	case "fresh":
		support.Fresh()
	case "seed":
		connection.Open()
		container.CreateDefault()
		support.Seed()
	case "serve":
		connection.Open()
		app := container.CreateDefault()
		app.ServiceStatus().SetLivez(true)
		serve(app)
	case "wait-and-serve":
		connection.WaitSQL()
		connection.Open()
		app := container.CreateDefault()
		app.ServiceStatus().SetLivez(true)
		serve(container.Container)
	default:
		flag.Usage()
		os.Exit(1)
	}
}

func serve(app container.AppInterface) {
	server := routes.NewChiRoutes(app)
	log.Println("Запускаем веб-сервер на " + extURL())
	app.ServiceStatus().SetReadyz(true)
	err := http.ListenAndServe(bindAddr(), server)
	log.Fatal(err)
}

func usage() {
	fmt.Fprintln(flag.CommandLine.Output(), "Приложение для нагрузочного тестирования сервиса агрегации.")
	fmt.Fprintln(flag.CommandLine.Output(), `
Изпользование:	aggregation_service <команда>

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
