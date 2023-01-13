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

## Сборка и доставка на окружения

 ...

## CLI-интерфейс сервиса

```
service-simple wait-sql   Ожидать появления соединения с SQL-сервером
service-simple migrate    Создать таблицы в БД
service-simple fresh      Пересоздать таблицы в БД
service-simple seed       Заполнить справочник продуктов
service-simple serve      Запустить сервер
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
curl http://127.0.0.1:8080/box/put-pack -H 'content-type: application/json' --data '{"sscc": "000000000000000001", "created": "2022-12-01T06:45:15+07:00", "sgtins": ["04603988000001IE9HALA4IBIH1", "04603988000001JE91ALA4H5J18"]}' -v
```

```bash
curl http://127.0.0.1:8080/box/list-by-sgtin -H 'content-type: application/json' --data '["04603988000001IE9HALA4IBIH1", "04603988000001JE91ALA4H5J18", "04603988000001BE94ALA512B4H"]' -v
```

```bash
curl http://127.0.0.1:8080/pack/list-by-gtin -H 'content-type: application/json' --data '{"gtin": "04603988000001"}' -v
```

## Особенности реализации

Т.к. приложение небольшое и есть требования по высокой нагрузке и высокой надёжности, то приложение спректированно больше как микросервис.
Отдавалось предпочтение структурно простым и реализуемым меньшим количеством кода решениям.

Используются пакеты:

 - https://github.com/spf13/viper (конфиг)
 - https://github.com/go-chi/chi (роутер)
 - https://github.com/go-playground/validator (влидатор)
 - https://github.com/prometheus/client_golang (клиент prometheus)

Тесты интеграционные и деструктивные. Требуют наличия БД и портят её.

