package usecase

import (
	"context"
	"expero_service/database"
	"expero_service/errors"
	"time"
)

func PutPackInBox(ctx context.Context, sscc database.T_SSCC, created time.Time, stgins []database.T_SGTIN) error {
	return errors.ERR_UNIMPLEMENTED
}
