package usecase

import (
	"context"
	"expero_service/database"
	"expero_service/errors"
)

type PackListByGTIN struct {
}

func GetPackListByGTIN(ctx context.Context, gtin []database.T_GTIN) (PackListByGTIN, error) {
	res := PackListByGTIN{}
	return res, errors.ERR_UNIMPLEMENTED
}
