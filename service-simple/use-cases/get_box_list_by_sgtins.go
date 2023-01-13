package usecase

import (
	"context"
	"expero_service/database"
	"expero_service/errors"
)

type BoxListBySGTINs struct {
}

func GetBoxListBySGTINs(ctx context.Context, sgtins []database.T_SGTIN) (BoxListBySGTINs, error) {
	res := BoxListBySGTINs{}
	return res, errors.ERR_UNIMPLEMENTED
}
