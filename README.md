# Тестовое задание EXPERO

Реализовать сервис регистрирующий по HTTP-протоколу операции упаковки товаров в коробки с упаковочных линий.

[Полный текст задания](ТЗ_golang2.txt).

## Запуск

Запустить сервис из исходников для тестировния. Каждый запуск пересоздаёт базу.
```bash
make start
```

Остановить работающий сервис.
```bash
make stop
```

Запустить тесты.
```bash
make test
```
Тесты интеграционные и деструктивные. Требуют наличия БД и портят её. `docker-compose.yaml` и `.env` в исходниках настроены под тесты.


## Сборка и доставка на окружения

Собрать docker-образ (в папку build/).
```bash
make image
```
Образ тегается `aggregation_service:latest` и сохраняется в файл `build/aggregation_service.tar.gz`

 
Собрать docker-образ (в папку build/).
```bash
make deploy
```

## CLI-интерфейс сервиса

```
aggregation_service wait-sql        Ожидать появления соединения с SQL-сервером
aggregation_service migrate         Создать таблицы в БД
aggregation_service fresh           Пересоздать таблицы в БД
aggregation_service seed            Заполнить справочник продуктов
aggregation_service serve           Запустить сервер
aggregation_service wait-and-serve  wait-sql + serve
```

Можно запускать из собранного образа:

```bash
docker run -p 8081:8080 aggregation_service:latest serve
```

## Стркутура API

```
 * Агрегация
 POST /box/put-pack
 * Получение коробок по списку SGTIN
 POST /box/list-by-sgtin 
 * Получение списка всех упакованных пачек
 POST /pack/list-by-gtin
 * Метрики prometheus
 GET /metrics
```

```bash
curl http://127.0.0.1:8080/api/v0/box/put-pack -H 'content-type: application/json' --data '{"sscc": "000000000000000002", "created": "2022-12-01T06:45:15+07:00", "sgtins": ["04603988000001IE9HALA4IBIH1", "04603988000001JE91ALA4H5J18"]}' -v
```

```bash
curl http://127.0.0.1:8080/api/v0/box/list-by-sgtin -H 'content-type: application/json' --data '["04603988000001IE9HALA4IBIH1", "04603988000001JE91ALA4H5J18", "04603988000001BE94ALA512B4H"]' -v
```

```bash
curl http://127.0.0.1:8080/api/v0/pack/list-by-gtin -H 'content-type: application/json' --data '{"gtin": "04603988000001"}' -v
```

## Утилита нагрузочного тестирования

Реализавана одним файлом ([benchmark.go](benchmark/benchmark.go)).

Собирается и запускается отдельно о сервиса.

```bash
go build -o ./build/benchmark ./benchmark/benchmark.go
./build/benchmark --help
```

Пример использования:

```bash
go run ./service-simple/cmd/benchmark/benchmark.go -n 5000 -gtins "04603988000003,04603988000004" http://127.0.0.1:8080/api/v0/box/put-pack
```

При генерации тестовых данных бенчмарк нумерует коробки и пачки последовательно, что приводит к большому числу ошибок повторного использования sscc и аггрегации одного sgtin в разные коробки. Желательно сбрасывать базу перед нагрузочным тестированием командами fresh и seed.

## Особенности реализации

Т.к. приложение небольшое и есть требования по высокой нагрузке и высокой надёжности, то приложение спректированно больше как микросервис.
Отдавалось предпочтение структурно простым, реализуемым меньшим количеством кода, но в то же время хорошо пригодным к рефакторингу под любые требования, решениям.

Используются пакеты:

 - https://github.com/spf13/viper (конфиг)
 - https://github.com/go-chi/chi (роутер)
 - https://github.com/golang-migrate/migrate (мигратор)
 - https://github.com/go-playground/validator (влидатор)
 - https://github.com/prometheus/client_golang (клиент prometheus)

