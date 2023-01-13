package controllers

import (
	"encoding/json"
	"net/http"
)

func writeError(res http.ResponseWriter, code int, object error) {
	res.Header().Add("content-type", "application/json")
	res.WriteHeader(http.StatusNotAcceptable)

	data, _ := json.Marshal(
		BoxPutPackOutput{
			Ok:        false,
			Error:     object.Error(),
			ErrorCode: code,
		},
	)
	res.Write(data)
}
