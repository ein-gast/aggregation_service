package repo_interface

import (
	"context"
	"expero_service/models"
	"time"
)

type PackInBox struct {
	SGTIN models.T_SGTIN
	SSCC  models.T_SSCC
}

type ProductRepoInterface interface {
	PersistProduct(ctx context.Context, product models.T_Product) error
	GetProduct(ctx context.Context, gtin models.T_GTIN) (models.T_Product, error)
}

type BoxContentRepoInterface interface {
	PersistBoxContent(ctx context.Context, sscc models.T_SSCC, gtin models.T_GTIN, created time.Time, records []models.T_BoxRec) error
	GetBoxContent(ctx context.Context, sscc models.T_SSCC) ([]models.T_BoxRec, error)
	GetBoxListForSGTINs(ctx context.Context, sgtins []models.T_SGTIN) (map[models.T_SGTIN]*models.T_SSCC, error)
	GetPackListByGTIN(ctx context.Context, gtin models.T_GTIN) (chan PackInBox, error)
}
