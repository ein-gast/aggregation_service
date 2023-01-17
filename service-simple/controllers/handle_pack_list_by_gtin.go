package controllers

import (
	"encoding/csv"
	"encoding/json"
	"expero_service/models"
	usecase "expero_service/use-cases"
	"io/ioutil"
	"net/http"
)

type PackListByGTINRequest struct {
	GTIN models.T_GTIN `json:"gtin" valid:"gtin" example:"04603988000001" required:"true"`
}

// Получение списка всех упакованных пачек и их коробок для указанного GTIN в формате csv:
//
//	Входные данные:
//	POST application/json:
//	{"gtin": "04603988000001"}
//
//	Выходные данные:
//	text/csv: (pack:box) sgtin:sscc
//	04603988000001IE9HALA4IBIH1,000000000000000001
//	04603988000001JE91ALA4H5J18,000000000000000001
//	04603988000001KE91ALA517K1J,000000000000000001
//	046039880000015E9FALA4L95F8,000000000000000001
func PackListByGTIN(res http.ResponseWriter, req *http.Request, ucont usecase.UseCaseContainer) {
	ctx := req.Context()
	var input PackListByGTINRequest

	data, err := ioutil.ReadAll(req.Body)
	if err != nil {
		writeError(res, err)
		return
	}

	err = json.Unmarshal(data, &input)
	if err != nil {
		writeError(res, err)
		return
	}
	err = ValidateInput(input)
	if err != nil {
		writeError(res, err)
		return
	}

	records, err := usecase.GetPackListByGTIN(ctx, ucont, input.GTIN)
	if err != nil {
		writeError(res, err)
		return
	}

	res.Header().Add("content-type", "text/plain")
	res.WriteHeader(http.StatusOK)

	w := csv.NewWriter(res)
	defer w.Flush()
	for {
		record, ok := <-records
		if !ok {
			break
		}
		w.Write([]string{string(record.SGTIN), string(record.SSCC)})
	}
}
