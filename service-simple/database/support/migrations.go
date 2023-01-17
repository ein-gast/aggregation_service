package support

import (
	"expero_service/database/connection"
	"log"
	"sort"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql"

	// _ "github.com/golang-migrate/migrate/v4/database/postgres"

	bindata "github.com/golang-migrate/migrate/v4/source/go_bindata"
)

var migrations_sql = map[string]string{
	"01_product.up.sql": `
		CREATE TABLE product (
			gtin char(14) CHARACTER SET ascii COLLATE ascii_general_ci NOT NULL COMMENT 'код продукта',
			name TEXT NOT NULL COMMENT 'название продукта',
			max_in_box INTEGER UNSIGNED DEFAULT 0 NOT NULL COMMENT 'сколько пачек максимально можно сунуть в коробку',
			CONSTRAINT products_PK PRIMARY KEY (gtin)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
		`,

	"01_product.down.sql": `DROP TABLE product;`,

	"02_operation.up.sql": `
		CREATE TABLE operation (
			sscc char(18) NOT NULL COMMENT 'код коробки',
			gtin char(14) NOT NULL COMMENT 'код продукта',
			created_at datetime NOT NULL DEFAULT NOW(),
			PRIMARY KEY (sscc, gtin),
			UNIQUE KEY operation_UN (sscc),
			KEY operation_gtin_IDX (gtin) USING BTREE,
			KEY operation_created_at_IDX (created_at) USING BTREE,
			CONSTRAINT products_FK FOREIGN KEY (gtin) REFERENCES product (gtin)
		) ENGINE=InnoDB DEFAULT CHARSET=ascii;
		`,

	"02_operation.down.sql": `DROP TABLE operation;`,

	"03_box_content.up.sql": `
		CREATE TABLE box_content (
			sscc char(18) NOT NULL,
			sgtin char(27) NOT NULL,
			PRIMARY KEY (sscc, sgtin),
			UNIQUE KEY operation_UN (sgtin),
			CONSTRAINT operations_FK FOREIGN KEY (sscc) REFERENCES operation (sscc)
		  ) ENGINE=InnoDB DEFAULT CHARSET=ascii;
		`,

	"03_box_content.down.sql": `DROP TABLE box_content;`,
}

type byAlpha []string

func (a byAlpha) Len() int           { return len(a) }
func (a byAlpha) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a byAlpha) Less(i, j int) bool { return a[i] < a[j] }

func createMigrator(db connection.DBServiceInterface) *migrate.Migrate {
	s := bindata.Resource(
		func() []string {
			keys := make([]string, 0, len(migrations_sql))
			for k := range migrations_sql {
				keys = append(keys, k)
			}
			sort.Sort(byAlpha(keys))
			return keys
		}(),
		func(name string) ([]byte, error) {
			return []byte(migrations_sql[name]), nil
		},
	)

	data, err := bindata.WithInstance(s)
	if err != nil {
		panic(err)
	}

	m, err := migrate.NewWithSourceInstance("go-bindata", data, "mysql://"+db.DSN())
	if err != nil {
		panic(err)
	}

	return m
}

func Migrate(db connection.DBServiceInterface) {
	m := createMigrator(db)

	log.Println("Мигрируем БД...")

	err := m.Up()

	if err != nil && err != migrate.ErrNoChange {
		panic(err)
	}
}

func Fresh(db connection.DBServiceInterface) {
	m := createMigrator(db)

	log.Println("Откатываем БД...")

	err := m.Down()
	if err != nil && err != migrate.ErrNoChange {
		panic(err)
	}

	log.Println("Мигрируем БД...")

	err = m.Up()

	if err != nil && err != migrate.ErrNoChange {
		panic(err)
	}
}
