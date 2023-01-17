package mysql

import (
	"context"
	"database/sql"
	"expero_service/database/connection"
	"expero_service/errors"
	"expero_service/models"
	"expero_service/repository/repo_interface"
	"regexp"
	"strings"
	"time"
)

type ProductRepo struct {
	dbService    connection.DBServiceInterface
	sqlSelect    string
	sqlSelectAll string
	sqlInsert    string
}

type BoxContentRepo struct {
	dbService                  connection.DBServiceInterface
	sqlSelect                  string
	sqlSelectByGTIN            string
	sqlSelectBySGTIN           string
	sqlSelectBySGTINinOtherBox string
	sqlSelectDupOp             string
	sqlInsertOp                string
	sqlInsertBox               string
}

func NewProductRepo(db connection.DBServiceInterface) *ProductRepo {
	return &ProductRepo{
		dbService:    db,
		sqlSelect:    "SELECT * FROM product WHERE `gtin`=?",
		sqlSelectAll: "SELECT * FROM product",
		sqlInsert:    "INSERT IGNORE INTO product (`gtin`, `name`, `max_in_box`) VALUES (?, ?, ?)",
	}
}

func NewBoxContentRepo(db connection.DBServiceInterface) *BoxContentRepo {
	return &BoxContentRepo{
		dbService:                  db,
		sqlSelect:                  "SELECT bc.sgtin, bc.sscc FROM box_content bc WHERE sscc = ?",
		sqlSelectByGTIN:            "SELECT bc.sgtin, bc.sscc FROM operation op NATURAL JOIN box_content bc WHERE op.gtin = ?",
		sqlSelectBySGTIN:           "SELECT bc.sgtin, bc.sscc FROM box_content bc WHERE bc.sgtin = ?",
		sqlSelectBySGTINinOtherBox: "SELECT bc.sgtin, bc.sscc FROM box_content bc WHERE bc.sscc != ? AND bc.sgtin = ?",
		sqlSelectDupOp:             "SELECT `sscc` FROM operation WHERE sscc = ?",
		sqlInsertOp:                "INSERT INTO operation (`sscc`, `gtin`, `created_at`) VALUES (?, ?, ?)",
		sqlInsertBox:               "INSERT INTO `box_content` (`sscc`, `sgtin`) VALUES (?, ?)",
	}
}

var regMysqlCode = regexp.MustCompile(`^error \d+`)

func isMySQLErrorUniqueConstarin(err error) bool {
	// see https://dev.mysql.com/doc/mysql-errors/8.0/en/server-error-reference.html
	match := regMysqlCode.Find([]byte(strings.ToLower(err.Error())))
	if match == nil {
		return false
	}
	switch string(match) {
	case `error 1062`, `error 1169`:
		return true
	}
	return false
}

func (repo *ProductRepo) db() *sql.DB {
	return repo.dbService.DB()
}

func (repo *ProductRepo) PersistProduct(ctx context.Context, product models.T_Product) error {
	_, err := repo.db().ExecContext(ctx, repo.sqlInsert, product.GTIN, product.Name, product.MaxInBox)
	return err
}

func (repo *ProductRepo) GetProduct(ctx context.Context, gtin models.T_GTIN) (models.T_Product, error) {
	product := models.T_Product{}

	row := repo.db().QueryRowContext(ctx, repo.sqlSelect, gtin)
	if row.Err() != nil {
		return product, row.Err()
	}

	err := row.Scan(&product.GTIN, &product.Name, &product.MaxInBox)
	if err == sql.ErrNoRows {
		return product, errors.ERR_DB_NOTFOUND
	}
	if err != nil {
		return product, err
	}
	return product, nil
}

func (repo *BoxContentRepo) db() *sql.DB {
	return repo.dbService.DB()
}

func (repo *BoxContentRepo) PersistBoxContent(ctx context.Context, sscc models.T_SSCC, gtin models.T_GTIN, created time.Time, records []models.T_BoxRec) error {
	tx, err := repo.db().BeginTx(ctx, nil)
	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.ExecContext(ctx, repo.sqlInsertOp, sscc, gtin, created)
	if err != nil {
		tx.Rollback()
		if isMySQLErrorUniqueConstarin(err) {
			return errors.ERR_AGGR_1_SSCC_BOX_DUPLICATE
		} else {
			return err
		}
	}

	for _, box_rec := range records {
		_, err = tx.ExecContext(ctx, repo.sqlInsertBox, box_rec.SSCC, box_rec.SGTIN)
		if err != nil {
			tx.Rollback()
			if isMySQLErrorUniqueConstarin(err) {
				return errors.ERR_AGGR_2_SSCC_PACKS_DUPLICATE
			} else {
				return err
			}
		}
	}
	err = tx.Commit()
	if err != nil {
		return err
	}
	return nil
}

func (repo *BoxContentRepo) GetBoxContent(ctx context.Context, sscc models.T_SSCC) ([]models.T_BoxRec, error) {
	result := make([]models.T_BoxRec, 0, 500)

	rows, err := repo.db().QueryContext(ctx, repo.sqlSelect, sscc)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		var rec models.T_BoxRec
		err := rows.Scan(&rec.SGTIN, &rec.SSCC)
		if err != nil {
			return result, err
		}
		result = append(result, rec)
	}
	if err = rows.Err(); err != nil {
		return result, err
	}

	return result, nil
}

func (repo *BoxContentRepo) GetPackListByGTIN(ctx context.Context, gtin models.T_GTIN) (chan repo_interface.PackInBox, error) {
	result := make(chan repo_interface.PackInBox, 500)

	rows, err := repo.db().QueryContext(ctx, repo.sqlSelectByGTIN, gtin)
	if err != nil {
		return result, err
	}

	go func() {
		defer rows.Close()
		defer close(result)
		for rows.Next() {
			var rec repo_interface.PackInBox
			select {
			case <-ctx.Done():
				return
			default:
				err := rows.Scan(&rec.SGTIN, &rec.SSCC)
				if err != nil {
					return
				}
				result <- rec
			}
		}
		if err = rows.Err(); err != nil {
			return
		}
	}()

	return result, nil
}

func (repo *BoxContentRepo) GetBoxListForSGTINs(ctx context.Context, sgtins []models.T_SGTIN) (map[models.T_SGTIN]*models.T_SSCC, error) {
	result := make(map[models.T_SGTIN]*models.T_SSCC, len(sgtins)*50)

	for _, sgtin := range sgtins {
		rows, err := repo.db().QueryContext(ctx, repo.sqlSelectBySGTIN, sgtin)
		if err != nil {
			return result, err
		}

		result[sgtin] = nil
		for rows.Next() {
			var r_stgin models.T_SGTIN
			var r_sscc models.T_SSCC

			err := rows.Scan(&r_stgin, &r_sscc)
			if err != nil {
				return result, err
			}
			result[sgtin] = &r_sscc
		}
		if err = rows.Err(); err != nil {
			return result, err
		}
	}

	return result, nil
}
