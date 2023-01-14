package controllers

import (
	"encoding/json"
	"expero_service/errors"
	"net/http"
)

func writeError(res http.ResponseWriter, object error) {
	var code int
	switch object {
	case errors.ERR_AGGR_1_SSCC_BOX_DUPLICATE:
		code = 1
	case errors.ERR_AGGR_2_SSCC_PACKS_DUPLICATE:
		code = 2
	case errors.ERR_AGGR_3_BOX_MULIPLE_GTINS:
		code = 3
	case errors.ERR_AGGR_4_PROD_CNT_OVERFLOW:
		code = 4
	case errors.ERR_AGGR_5_UNKNOWN_GTIN:
		code = 5
	default:
		code = 999
	}

	res.Header().Add("content-type", "application/json")
	res.WriteHeader(http.StatusNotAcceptable)

	data, _ := json.Marshal(
		BoxPutPackResponse{
			Ok:        false,
			Error:     object.Error(),
			ErrorCode: code,
		},
	)
	res.Write(data)
}
