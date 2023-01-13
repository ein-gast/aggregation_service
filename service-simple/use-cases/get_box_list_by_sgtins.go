package usecase

import (
	"context"
	"expero_service/container"
	"expero_service/database"
)

type BoxListBySGTINs map[database.T_SGTIN]*database.T_SSCC

func GetBoxListBySGTINs(ctx context.Context, sgtins []database.T_SGTIN) (BoxListBySGTINs, error) {
	return container.Container.BoxContentRepo().GetBoxListForSGTINs(sgtins)
}
