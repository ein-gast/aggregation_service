package connection

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type DBServiceInterface interface {
	DB() *sql.DB
	Open()
	WaitSQL()
	DSN() string
}

type DBService struct {
	db_ptr *sql.DB
	params struct {
		MYSQL_HOST     string
		MYSQL_PORT     string
		MYSQL_DATABASE string
		MYSQL_USER     string
		MYSQL_PASSWORD string
	}
}

func NewDbService(host, port, database, user, pass string) *DBService {
	res := DBService{}
	res.params.MYSQL_HOST = host
	res.params.MYSQL_PORT = port
	res.params.MYSQL_DATABASE = database
	res.params.MYSQL_USER = user
	res.params.MYSQL_PASSWORD = pass
	return &res
}

func (db *DBService) DB() *sql.DB {
	return db.db_ptr
}

func (db *DBService) DSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?multiStatements=true&autocommit=1",
		db.params.MYSQL_USER,
		db.params.MYSQL_PASSWORD,
		db.params.MYSQL_HOST,
		db.params.MYSQL_PORT,
		db.params.MYSQL_DATABASE,
	)
}

func (db *DBService) Open() {
	if db.db_ptr != nil {
		log.Println("Пропускаем повторное открытие БД")
		return
	}

	log.Printf("Используем БД %s:%s", db.params.MYSQL_HOST, db.params.MYSQL_PORT)
	db_ptr, err := sql.Open("mysql", db.DSN())
	if err != nil {
		panic(err)
	}
	db.db_ptr = db_ptr
}

// нужно длясинхронизации внутри докер-окружений
func (db *DBService) WaitSQL() {
	var db_ptr *sql.DB
	var err error
	log.Printf("Ожидание SQL-сервера %s:%s", db.params.MYSQL_HOST, db.params.MYSQL_PORT)
	for {
		db_ptr, err = sql.Open("mysql", db.DSN())
		if err == nil {
			break
		}
		defer db_ptr.Close()
		time.Sleep(time.Second)
	}
	log.Printf("SQL-сервер появился")
	log.Printf("Ждем успешного выполнения запроса")
	for {
		_, err := db_ptr.Exec("SELECT 1")
		if err == nil {
			break
		}
		time.Sleep(time.Second)
	}
	log.Printf("SQL-сервер работает")
}
