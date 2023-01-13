package controllers

import (
	"encoding/json"
	"expero_service/database"
	"expero_service/errors"
	"expero_service/monitoring"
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

	var gtin database.T_GTIN
	var r_gtin database.T_GTIN
	var created time.Time
	var box_content = []database.T_BoxRec{}

	created, _ = time.Parse(time.RFC3339, input.Created)

	for _, stgin := range input.STGINs {
		r_gtin, _ = database.FromSGTIN(stgin)
		if gtin == "" {
			gtin = r_gtin
		}
		if gtin != r_gtin {
			writeError(res, 1, errors.ERR_AGGR_BOX_MULIPLE_GTINS)
			return
		}
		box_content = append(box_content, database.T_BoxRec{SGTIN: stgin, SSCC: input.SSCC})
	}

	prepo := database.NewProductRepo()
	product, err := prepo.GetProduct(gtin)
	if err == errors.ERR_DB_NOTFOUND {
		writeError(res, 1, errors.ERR_AGGR_UNKNOWN_GTIN)
		return
	}
	if err != nil {
		writeError(res, 1, err)
		return
	}

	if product.MaxInBox < uint(len(box_content)) {
		// log.Println(product, len(box_content))
		writeError(res, 1, errors.ERR_AGGR_PROD_CNT_OVERFLOW)
		return
	}

	brepo := database.NewBoxContentRepo()
	err = brepo.PersistBoxContent(input.SSCC, gtin, created, box_content)
	if err != nil {
		//log.Println()
		writeError(res, 1, err)
		return
	}

	res.Header().Add("content-type", "application/json")
	res.WriteHeader(200)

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
