package usecase

import (
	"context"
	"expero_service/models"
)

type BoxListBySGTINs map[models.T_SGTIN]*models.T_SSCC

func GetBoxListBySGTINs(ctx context.Context, usecase UseCaseContainer, sgtins []models.T_SGTIN) (BoxListBySGTINs, error) {
	return usecase.boxRepo.GetBoxListForSGTINs(ctx, sgtins)
}
