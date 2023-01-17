package controllers

import (
	"encoding/json"
	"expero_service/errors"
	"net/http"
)

func writeSuccess(res http.ResponseWriter, r any) {
	data, _ := json.Marshal(r)

	res.Header().Add("content-type", "application/json")
	res.WriteHeader(http.StatusOK)
	res.Write(data)
}

func writeError(res http.ResponseWriter, object error) {
	data, _ := json.Marshal(
		BoxPutPackResponse{
			Ok:        false,
			Error:     object.Error(),
			ErrorCode: errors.GetErrorCode(object),
		},
	)

	res.Header().Add("content-type", "application/json")
	res.WriteHeader(http.StatusNotAcceptable)
	res.Write(data)
}
