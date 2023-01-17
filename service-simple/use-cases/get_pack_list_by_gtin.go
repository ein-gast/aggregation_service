package usecase

import (
	"context"
	"expero_service/models"
	"expero_service/repository/repo_interface"
)

// type PackListByGTIN []struct {
// 	SGTIN models.T_SGTIN
// 	SSCC  models.T_SSCC
// }

type PackListByGTIN chan repo_interface.PackInBox

func GetPackListByGTIN(ctx context.Context, usecase UseCaseContainer, gtin models.T_GTIN) (PackListByGTIN, error) {
	return usecase.boxRepo.GetPackListByGTIN(ctx, gtin)
}
