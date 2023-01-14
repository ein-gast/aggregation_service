package usecase

import (
	"context"
	"expero_service/container"
	"expero_service/database"
	"expero_service/errors"
	"expero_service/monitoring"
	"time"
)

func PutPackInBox(ctx context.Context, sscc database.T_SSCC, created time.Time, sgtins []database.T_SGTIN) error {
	// monitoring
	start := time.Now()
	container := container.Container

	var gtin database.T_GTIN
	var r_gtin database.T_GTIN
	var box_content = []database.T_BoxRec{}

	for _, stgin := range sgtins {
		r_gtin, _ = database.FromSGTIN(stgin)
		if gtin == "" {
			gtin = r_gtin
		}
		if gtin != r_gtin {
			return errors.ERR_AGGR_3_BOX_MULIPLE_GTINS
		}
		box_content = append(box_content, database.T_BoxRec{SGTIN: stgin, SSCC: sscc})
	}

	product, err := container.ProductRepo().GetProduct(gtin)
	if err == errors.ERR_DB_NOTFOUND {
		return errors.ERR_AGGR_5_UNKNOWN_GTIN
	}
	if err != nil {
		return err
	}

	if product.MaxInBox < uint(len(box_content)) {
		return errors.ERR_AGGR_4_PROD_CNT_OVERFLOW
	}

	err = container.BoxContentRepo().PersistBoxContent(sscc, gtin, created, box_content)
	if err != nil {
		return err
	}

	// monitoring
	incBoxPutPackMetrics(time.Now().Sub(start))

	return nil
}

func incBoxPutPackMetrics(d time.Duration) {
	monitoring.IncAggrOpCount()
	monitoring.IncAggrTime(d)
}
