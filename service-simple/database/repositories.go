package database

import (
	"expero_service/errors"
	"time"
)

type ProductRepoInterface interface {
	PersistProduct(product T_Product) error
	GetProduct(gtin T_GTIN) (T_Product, error)
}

type BoxContentRepoInterface interface {
	PersistBoxContent(sscc T_SSCC, gtin T_GTIN, created time.Time, records []T_BoxRec) error
	GetBoxContent(sscc T_SSCC) ([]T_BoxRec, error)
	GetBoxListForSGTINs(sgtins []T_SGTIN) (map[T_SGTIN]*T_SSCC, error)
	GetPackListByGTIN(gtin T_GTIN) ([]struct {
		SGTIN T_SGTIN
		SSCC  T_SSCC
	}, error)
}

type ProductRepo struct {
	sqlSelect    string
	sqlSelectAll string
	sqlInsert    string
}

type BoxContentRepo struct {
	sqlSelect        string
	sqlSelectByGTIN  string
	sqlSelectBySGTIN string
	sqlInsertOp      string
	sqlInsertBox     string
}

func NewProductRepo() *ProductRepo {
	return &ProductRepo{
		sqlSelect:    "SELECT * FROM product WHERE `gtin`=?",
		sqlSelectAll: "SELECT * FROM product",
		sqlInsert:    "INSERT IGNORE INTO product (`gtin`, `name`, `max_in_box`) VALUES (?, ?, ?)",
	}
}

func NewBoxContentRepo() *BoxContentRepo {
	return &BoxContentRepo{
		sqlSelect:        "SELECT bc.sgtin, bc.sscc FROM box_content bc WHERE sscc = ? ORDER BY sgtin",
		sqlSelectByGTIN:  "SELECT bc.sgtin, bc.sscc FROM operation op NATURAL JOIN box_content bc WHERE op.gtin = ? ORDER BY sgtin",
		sqlSelectBySGTIN: "SELECT bc.sgtin, bc.sscc FROM box_content bc WHERE bc.sgtin = ?",
		sqlInsertOp:      "INSERT INTO operation (`sscc`, `gtin`, `created_at`) VALUES (?, ?, ?)",
		sqlInsertBox:     "INSERT INTO `box_content` (`sscc`, `sgtin`) VALUES (?, ?)",
	}
}

func (repo *ProductRepo) PersistProduct(product T_Product) error {
	_, err := DB().Exec(repo.sqlInsert, product.GTIN, product.Name, product.MaxInBox)
	return err
}

func (repo *ProductRepo) GetProduct(gtin T_GTIN) (T_Product, error) {
	product := T_Product{}

	rows, err := DB().Query(repo.sqlSelect, gtin)
	if err != nil {
		return product, err
	}
	defer rows.Close()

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
		tx.Rollback()
		return err
	}

	_, err = tx.Exec(repo.sqlInsertOp, sscc, gtin, created)
	if err != nil {
		tx.Rollback()
		return errors.ERR_AGGR_1_SSCC_BOX_DUPLICATE
	}
	if err != nil {
		tx.Rollback()
		return err
	}

	for _, box_rec := range records {
		_, err := tx.Exec(repo.sqlInsertBox, box_rec.SSCC, box_rec.SGTIN)
		if err != nil {
			tx.Rollback()
			return errors.ERR_AGGR_2_SSCC_PACKS_DUPLICATE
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

	rows, err := DB().Query(repo.sqlSelect, sscc)
	if err != nil {
		return result, err
	}
	defer rows.Close()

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

	rows, err := DB().Query(repo.sqlSelectByGTIN, gtin)
	if err != nil {
		return result, err
	}
	defer rows.Close()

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
		rows, err := DB().Query(repo.sqlSelectBySGTIN, sgtin)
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
