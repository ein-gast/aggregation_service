package usecase

import (
	"context"
	"expero_service/container"
	"expero_service/models"
)

type BoxListBySGTINs map[models.T_SGTIN]*models.T_SSCC

func GetBoxListBySGTINs(ctx context.Context, sgtins []models.T_SGTIN) (BoxListBySGTINs, error) {
	return container.Container.BoxContentRepo().GetBoxListForSGTINs(ctx, sgtins)
}
