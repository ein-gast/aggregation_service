package database

import (
	"database/sql"
	"expero_service/errors"
	"log"
	"time"
)

// todo stmt.Close() <-!

type ProductRepo struct {
	stmtSelect    *sql.Stmt
	stmtSelectAll *sql.Stmt
	stmtInsert    *sql.Stmt
}

type BoxContentRepo struct {
	stmtSelect        *sql.Stmt
	stmtSelectByGTIN  *sql.Stmt
	stmtSelectBySGTIN *sql.Stmt
	stmtInsertOp      *sql.Stmt
	stmtInsertBox     *sql.Stmt
}

func NewProductRepo() *ProductRepo {
	r := ProductRepo{}
	var err error
	r.stmtSelect, err = DB().Prepare("SELECT * FROM product WHERE `gtin`=?")
	if err != nil {
		log.Fatal(err)
	}
	r.stmtSelectAll, err = DB().Prepare("SELECT * FROM product")
	if err != nil {
		log.Fatal(err)
	}
	r.stmtInsert, err = DB().Prepare("INSERT IGNORE INTO product (`gtin`, `name`, `max_in_box`) VALUES (?, ?, ?)")
	if err != nil {
		log.Fatal(err)
	}
	return &r
}

func NewBoxContentRepo() *BoxContentRepo {
	r := BoxContentRepo{}
	var err error
	r.stmtSelect, err = DB().Prepare("SELECT bc.sgtin, bc.sscc FROM box_content bc WHERE sscc = ? ORDER BY sgtin")
	if err != nil {
		log.Fatal(err)
	}
	r.stmtSelectByGTIN, err = DB().Prepare("SELECT bc.sgtin, bc.sscc FROM operation op NATURAL JOIN box_content bc WHERE op.gtin = ? ORDER BY sgtin")
	if err != nil {
		log.Fatal(err)
	}
	r.stmtSelectBySGTIN, err = DB().Prepare("SELECT bc.sgtin, bc.sscc FROM box_content bc WHERE bc.sgtin = ?")
	if err != nil {
		log.Fatal(err)
	}
	r.stmtInsertOp, err = DB().Prepare("INSERT INTO operation (`sscc`, `gtin`, `created_at`) VALUES (?, ?, ?)")
	if err != nil {
		log.Fatal(err)
	}
	r.stmtInsertBox, err = DB().Prepare("INSERT INTO `box_content` (`sscc`, `sgtin`) VALUES (?, ?)")
	if err != nil {
		log.Fatal(err)
	}
	return &r
}

func (repo *ProductRepo) PersistProduct(product T_Product) error {
	_, err := repo.stmtInsert.Exec(product.GTIN, product.Name, product.MaxInBox)
	return err
}

func (repo *ProductRepo) GetProduct(gtin T_GTIN) (T_Product, error) {
	product := T_Product{}
	rows, err := repo.stmtSelect.Query(gtin)
	if err != nil {
		return product, err
	}
	if !rows.Next() {
		return product, errors.ERR_DB_NOTFOUND
	}

	err = rows.Scan(&product.GTIN, &product.Name, &product.MaxInBox)
	if err != nil {
		return product, err
	}
	return product, err
}

func (repo *BoxContentRepo) PersistBoxContent(sscc T_SSCC, gtin T_GTIN, created time.Time, records []T_BoxRec) error {
	tx, err := DB().Begin()
	if err != nil {
		return err
	}

	_, err = repo.stmtInsertOp.Exec(sscc, gtin, created)
	if err != nil {
		return errors.ERR_AGGR_SSCC1
	}

	if err != nil {
		return err
	}
	for _, box_rec := range records {
		_, err := repo.stmtInsertBox.Exec(box_rec.SSCC, box_rec.SGTIN)
		if err != nil {
			return errors.ERR_AGGR_SSCC2
		}
	}
	err = tx.Commit()
	if err != nil {
		return err
	}
	return nil
}

func (repo *BoxContentRepo) GetBoxContent(sscc T_SSCC) ([]T_BoxRec, error) {
	result := make([]T_BoxRec, 0, 500)

	rows, err := repo.stmtSelect.Query(sscc)
	if err != nil {
		return result, err
	}

	for rows.Next() {
		var rec T_BoxRec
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

func (repo *BoxContentRepo) GetPackListByGTIN(gtin T_GTIN) ([]struct {
	SGTIN T_SGTIN
	SSCC  T_SSCC
}, error) {
	result := make([]struct {
		SGTIN T_SGTIN
		SSCC  T_SSCC
	}, 0, 500)

	rows, err := repo.stmtSelectByGTIN.Query(gtin)

	for rows.Next() {
		var rec struct {
			SGTIN T_SGTIN
			SSCC  T_SSCC
		}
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

func (repo *BoxContentRepo) GetBoxListForSGTINs(sgtins []T_SGTIN) (map[T_SGTIN]*T_SSCC, error) {
	result := make(map[T_SGTIN]*T_SSCC, len(sgtins)*50)

	for _, sgtin := range sgtins {
		rows, err := repo.stmtSelectBySGTIN.Query(sgtin)
		if err != nil {
			return result, err
		}

		result[sgtin] = nil
		for rows.Next() {
			var r_stgin T_SGTIN
			var r_sscc T_SSCC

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
