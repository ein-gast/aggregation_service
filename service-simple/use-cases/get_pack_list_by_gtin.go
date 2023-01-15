package usecase

import (
	"context"
	"expero_service/container"
	"expero_service/models"
)

type PackListByGTIN []struct {
	SGTIN models.T_SGTIN
	SSCC  models.T_SSCC
}

func GetPackListByGTIN(ctx context.Context, gtin models.T_GTIN) (PackListByGTIN, error) {
	return container.Container.BoxContentRepo().GetPackListByGTIN(ctx, gtin)
}
