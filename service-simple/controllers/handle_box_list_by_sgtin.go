package controllers

import (
	"context"
	"encoding/json"
	"expero_service/database"
	usecase "expero_service/use-cases"
	"io/ioutil"
	"net/http"
)

type BoxListBySGTINInput struct {
	Input []database.T_SGTIN `json:"input" validate:"sgtins" example:"04603988000001JE91ALA4H5J18" required:"true"`
}

type BoxListBySGTINOutput map[database.T_SGTIN]*database.T_SSCC

// * Получение коробок по списку SGTIN: на входе список SGTIN (не более 500), на выходе map с SGTIN в качестве ключа и SSCC коробки, в которой этот ключ находится,  в качестве значения, либо null, если пачка никуда не упакована
//
// Входные данные:
// POST application/json:
// ["04603988000001IE9HALA4IBIH1", "04603988000001JE91ALA4H5J18", "04603988000001BE94ALA512B4H"]
//
// Выходные данные:
// application/json
// {"04603988000001IE9HALA4IBIH1": "000000000000000001", "04603988000001JE91ALA4H5J18": "000000000000000001", "04603988000001BE94ALA512B4H": null}
func BoxListBySGTIN(res http.ResponseWriter, req *http.Request) {
	ctx := context.TODO()
	var wrapper BoxListBySGTINInput

	data, err := ioutil.ReadAll(req.Body)
	if err != nil {
		writeError(res, 1, err)
		return
	}

	err = json.Unmarshal(data, &wrapper.Input)
	if err != nil {
		writeError(res, 1, err)
		return
	}
	err = ValidateInput(wrapper)
	if err != nil {
		writeError(res, 1, err)
		return
	}

	output, err := usecase.GetBoxListBySGTINs(ctx, wrapper.Input)
	if err != nil {
		writeError(res, 1, err)
		return
	}

	data, _ = json.Marshal(output)

	res.Header().Add("content-type", "application/json")
	res.WriteHeader(http.StatusOK)
	res.Write(data)
}
