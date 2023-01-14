package database

import (
	"database/sql"
	"expero_service/configs"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

var db_ptr *sql.DB

func DB() *sql.DB {
	return db_ptr
}

func DSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?multiStatements=true",
		configs.Params.MYSQL_USER,
		configs.Params.MYSQL_PASSWORD,
		configs.Params.MYSQL_HOST,
		configs.Params.MYSQL_PORT,
		configs.Params.MYSQL_DATABASE,
	)
}

func Connect() {
	// user:password@tcp(host:port)/dbname?multiStatements=true
	log.Printf("Соединение с БД %s:%s", configs.Params.MYSQL_HOST, configs.Params.MYSQL_PORT)
	db, err := sql.Open("mysql", DSN())
	if err != nil {
		panic(err)
	}
	db_ptr = db
}

// нужно длясинхронизации внутри докер-окружений
func WaitSQL() {
	var db *sql.DB
	var err error
	log.Printf("Ожидание SQL-сервера %s:%s", configs.Params.MYSQL_HOST, configs.Params.MYSQL_PORT)
	for {
		db, err = sql.Open("mysql", DSN())
		if err == nil {
			break
		}
		defer db.Close()
		time.Sleep(time.Second)
	}
	log.Printf("SQL-сервер появился")
	log.Printf("Ждем успешного выполнения запроса")
	for {
		_, err := db.Exec("SELECT 1")
		if err == nil {
			break
		}
		time.Sleep(time.Second)
	}
	log.Printf("SQL-сервер работает")
}
