package controllers

import (
	"context"
	"encoding/json"
	"expero_service/database"
	"expero_service/monitoring"
	usecase "expero_service/use-cases"
	"io/ioutil"
	"net/http"
	"time"
)

type BBoxPutPackInput struct {
	SSCC    database.T_SSCC    `json:"sscc" validate:"sscc" example:"000000000000000001" required:"true"`
	Created string             `json:"created" validate:"rfc3339" required:"true"`
	STGINs  []database.T_SGTIN `json:"sgtins" validate:"sgtins" example:"0000000000000XXXXXXXXXXXXX1" required:"true"`
}

type BoxPutPackOutput struct {
	Ok        bool   `json:"ok" example:"true" required:"true"`
	Error     string `json:"error,omitempty" example:"Error message"`
	ErrorCode int    `json:"error_code,omitempty" example:"1"`
}

// Агрегация - процесс регистрации информации об упаковке пачек в коробку, в сервис передается SSCC коробки, время агрегации и набор пачек,
// которые в нее упаковывается, в ответ сервис отвечает, что все прошло успешно ok=true, либо ok=false и сообщение об ошибке и код ошибки.
//
//	Правила агрегации:
//	1. Не может быть нескольких коробок с одинаковым SSCC
//	2. Одна и та же пачка может быть агрегирована только в одну коробку
//	3. В одну коробку можно упаковывать только пачки с одинаковым GTIN
//	4. В одну коробку можно упаковать только N штук пачек, где N задается в справочнике продуктов
//	5. Нельзя агрегировать пачки с неизвестным GTIN
//
//	Входные данные:
//	POST application/json:
//	{"sscc": "000000000000000001", "created": "2022-12-01T06:45:15+07:00", "sgtins": ["04603988000001IE9HALA4IBIH1", "04603988000001JE91ALA4H5J18", "04603988000001KE91ALA517K1J", "046039880000015E9FALA4L95F8"]}
//
//	Выходные данные:
//	application/json:
//	{"ok": true}
func BoxPutPack(res http.ResponseWriter, req *http.Request) {
	ctx := context.TODO()
	var input BBoxPutPackInput

	data, err := ioutil.ReadAll(req.Body)
	if err != nil {
		writeError(res, 1, err)
		return
	}
	err = json.Unmarshal(data, &input)
	if err != nil {
		writeError(res, 1, err)
		return
	}
	err = ValidateInput(input)
	if err != nil {
		writeError(res, 1, err)
		return
	}
	created, err := time.Parse(time.RFC3339, input.Created)
	if err != nil {
		writeError(res, 1, err)
		return
	}

	err = usecase.PutPackInBox(ctx, input.SSCC, created, input.STGINs)
	if err != nil {
		writeError(res, 1, err)
		return
	}

	res.Header().Add("content-type", "application/json")
	res.WriteHeader(http.StatusOK)

	data, _ = json.Marshal(BoxPutPackOutput{Ok: true})
	res.Write(data)
}

func WrapHandlerByMetricsMiddleware(nextHandler http.HandlerFunc) http.HandlerFunc {
	return func(res http.ResponseWriter, req *http.Request) {
		start := time.Now()
		nextHandler(res, req)
		go incBoxPutPackMetrics(time.Now().Sub(start))
	}
}

func incBoxPutPackMetrics(d time.Duration) {
	monitoring.IncAggrOpCount()
	monitoring.IncAggrTime(d)
}
