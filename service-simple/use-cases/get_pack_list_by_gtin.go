package usecase

import (
	"context"
	"expero_service/container"
	"expero_service/database"
)

type PackListByGTIN []struct {
	SGTIN database.T_SGTIN
	SSCC  database.T_SSCC
}

func GetPackListByGTIN(ctx context.Context, gtin database.T_GTIN) (PackListByGTIN, error) {
	return container.Container.BoxContentRepo().GetPackListByGTIN(gtin)
}
