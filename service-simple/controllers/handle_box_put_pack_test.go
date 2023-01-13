package controllers

import (
	"encoding/json"
	"expero_service/configs"
	"expero_service/database"
	"expero_service/errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// Правила агрегации:
// (+)1. Не может быть нескольких коробок с одинаковым SSCC
// (+)2. Одна и та же пачка может быть агрегирована только в одну коробку
// (+)3. В одну коробку можно упаковывать только пачки с одинаковым GTIN
// (+)4. В одну коробку можно упаковать только N штук пачек, где N задается в справочнике продуктов
// (+)5. Нельзя агрегировать пачки с неизвестным GTIN

func TestBoxPutPack(t *testing.T) {
	// Успешное добавление
	configs.Init()
	database.Fresh()
	database.Connect()
	database.SeedProduct()
	database.SeedBoxContent()

	t.Run("Successfull aggregation", func(t *testing.T) {
		req := strings.NewReader(`{"sscc": "000000000000000002", "created": "2022-12-01T06:45:15+07:00", "sgtins": ["04603988000001IE9HALA4IBIH1", "04603988000001JE91ALA4H5J18", "04603988000001KE91ALA517K1J", "046039880000015E9FALA4L95F8"]}`)
		expected_resp := map[string]interface{}{"ok": true}
		expected_db := []database.T_BoxRec{
			{SGTIN: "046039880000015E9FALA4L95F8", SSCC: "000000000000000002"},
			{SGTIN: "04603988000001IE9HALA4IBIH1", SSCC: "000000000000000002"},
			{SGTIN: "04603988000001JE91ALA4H5J18", SSCC: "000000000000000002"},
			{SGTIN: "04603988000001KE91ALA517K1J", SSCC: "000000000000000002"},
		}

		ts := httptest.NewServer(http.HandlerFunc(BoxPutPack))
		defer ts.Close()

		res, err := http.Post(ts.URL, "application/json", req)
		if err != nil {
			log.Fatal(err)
		}

		respData, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			t.Error(err)
		}

		actual := map[string]interface{}{}
		err = json.Unmarshal(respData, &actual)
		if err != nil {
			t.Error(err)
		}

		if res.StatusCode != http.StatusOK {
			t.Error("Bad response code:", res.StatusCode)
		}

		if res.Header.Get("content-type") != "application/json" {
			t.Error("Bad content-type:", res.Header.Get("content-type"))
		}

		if !reflect.DeepEqual(expected_resp, actual) {
			t.Error("Bad response data:", string(respData))
		}

		actual_db, err := database.NewBoxContentRepo().GetBoxContent(database.T_SSCC("000000000000000002"))
		if !reflect.DeepEqual(expected_db, actual_db) {
			t.Error("Bad database data:", actual_db)
		}

	})

	// 1. Не может быть нескольких коробок с одинаковым SSCC
	database.Fresh()
	database.Connect()
	database.SeedProduct()
	database.SeedBoxContent()

	t.Run("Failed aggregation on double sscc", func(t *testing.T) {
		req := strings.NewReader(`{"sscc": "000000000000000001", "created": "2022-12-01T06:45:15+07:00", "sgtins": ["04603988000001IE9HALA4IBIH1", "04603988000001JE91ALA4H5J18", "04603988000001KE91ALA517K1J", "046039880000015E9FALA4L95F8"]}`)
		expected := map[string]interface{}{"ok": false, "error": errors.ERR_AGGR_SSCC_BOX_DUPLICATE.Error(), "error_code": float64(1)}

		ts := httptest.NewServer(http.HandlerFunc(BoxPutPack))
		defer ts.Close()

		res, err := http.Post(ts.URL, "application/json", req)
		if err != nil {
			log.Fatal(err)
		}

		respData, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			t.Error(err)
		}

		actual := map[string]interface{}{}
		err = json.Unmarshal(respData, &actual)
		if err != nil {
			t.Error(err)
		}

		if res.StatusCode == http.StatusOK {
			t.Error("Response must not be OK:", res.StatusCode)
		}

		if res.Header.Get("content-type") != "application/json" {
			t.Error("Bad content-type:", res.Header.Get("content-type"))
		}

		if !reflect.DeepEqual(expected, actual) {
			t.Error("Bad response data:", string(respData))
		}

	})

	// 2. Одна и та же пачка может быть агрегирована только в одну коробку
	database.Fresh()
	database.Connect()
	database.SeedProduct()
	database.SeedBoxContent()

	t.Run("Failed aggregation on double sgtins", func(t *testing.T) {
		req := strings.NewReader(`{"sscc": "000000000000000003", "created": "2022-12-01T06:45:15+07:00", "sgtins": ["04603988000002IE9HALA4IBIH1", "04603988000002JE91ALA4H5J18"]}`)
		expected := map[string]interface{}{"ok": false, "error": errors.ERR_AGGR_SSCC_PACKS_DUPLICATE.Error(), "error_code": float64(1)}

		ts := httptest.NewServer(http.HandlerFunc(BoxPutPack))
		defer ts.Close()

		res, err := http.Post(ts.URL, "application/json", req)
		if err != nil {
			log.Fatal(err)
		}

		respData, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			t.Error(err)
		}

		actual := map[string]interface{}{}
		err = json.Unmarshal(respData, &actual)
		if err != nil {
			t.Error(err)
		}

		if res.StatusCode == http.StatusOK {
			t.Error("Response must not be OK:", res.StatusCode)
		}
		if res.Header.Get("content-type") != "application/json" {
			t.Error("Bad content-type:", res.Header.Get("content-type"))
		}

		if !reflect.DeepEqual(expected, actual) {
			t.Error("Bad response data:", string(respData))
		}

	})

	// 3. В одну коробку можно упаковывать только пачки с одинаковым GTIN
	database.Fresh()
	database.Connect()
	database.SeedProduct()
	database.SeedBoxContent()

	t.Run("Failed aggregation on double gtin", func(t *testing.T) {
		req := strings.NewReader(`{"sscc": "000000000000000001", "created": "2022-12-01T06:45:15+07:00", "sgtins": ["04603988000001IE9HALA4IBIH1", "04603988000003JE91ALA4H5J18"]}`)
		expected := map[string]interface{}{"ok": false, "error": errors.ERR_AGGR_BOX_MULIPLE_GTINS.Error(), "error_code": float64(1)}

		ts := httptest.NewServer(http.HandlerFunc(BoxPutPack))
		defer ts.Close()

		res, err := http.Post(ts.URL, "application/json", req)
		if err != nil {
			log.Fatal(err)
		}

		respData, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			t.Error(err)
		}

		actual := map[string]interface{}{}
		err = json.Unmarshal(respData, &actual)
		if err != nil {
			t.Error(err)
		}

		if res.StatusCode == http.StatusOK {
			t.Error("Response must not be OK:", res.StatusCode)
		}

		if res.Header.Get("content-type") != "application/json" {
			t.Error("Bad content-type:", res.Header.Get("content-type"))
		}

		if !reflect.DeepEqual(expected, actual) {
			t.Error("Bad response data:", string(respData))
		}

	})

	// 4. В одну коробку можно упаковать только N штук пачек, где N задается в справочнике продуктов
	database.Fresh()
	database.Connect()
	database.SeedProduct()
	database.SeedBoxContent()

	t.Run("Failed aggregation on MaxInBox overflow", func(t *testing.T) {
		inData := `{"sscc": "000000000000000001", "created": "2022-12-01T06:45:15+07:00", "sgtins": ["04603988000001XXXXXXXXXX000"`
		for i := 1; i < 130; i++ {
			inData = inData + fmt.Sprintf(`, "04603988000001XXXXXXXXXX%03d"`, i)
		}
		inData = inData + `]}`

		req := strings.NewReader(inData)
		expected := map[string]interface{}{"ok": false, "error": errors.ERR_AGGR_PROD_CNT_OVERFLOW.Error(), "error_code": float64(1)}

		ts := httptest.NewServer(http.HandlerFunc(BoxPutPack))
		defer ts.Close()

		res, err := http.Post(ts.URL, "application/json", req)
		if err != nil {
			log.Fatal(err)
		}

		respData, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			t.Error(err)
		}

		actual := map[string]interface{}{}
		err = json.Unmarshal(respData, &actual)
		if err != nil {
			t.Error(err)
		}

		if res.StatusCode == http.StatusOK {
			t.Error("Response must not be OK:", res.StatusCode)
		}

		if res.Header.Get("content-type") != "application/json" {
			t.Error("Bad content-type:", res.Header.Get("content-type"))
		}

		if !reflect.DeepEqual(expected, actual) {
			t.Error("Bad response data:", string(respData))
		}

	})

	// (+)5. Нельзя агрегировать пачки с неизвестным GTIN
	database.Fresh()
	database.Connect()
	database.SeedProduct()
	database.SeedBoxContent()

	t.Run("Failed aggregation on unknown GTIN", func(t *testing.T) {
		req := strings.NewReader(`{"sscc": "000000000000000001", "created": "2022-12-01T06:45:15+07:00", "sgtins": ["05550000000001XXXXXXXXXX000"]}`)
		expected := map[string]interface{}{"ok": false, "error": errors.ERR_AGGR_UNKNOWN_GTIN.Error(), "error_code": float64(1)}

		ts := httptest.NewServer(http.HandlerFunc(BoxPutPack))
		defer ts.Close()

		res, err := http.Post(ts.URL, "application/json", req)
		if err != nil {
			log.Fatal(err)
		}

		respData, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			t.Error(err)
		}

		actual := map[string]interface{}{}
		err = json.Unmarshal(respData, &actual)
		if err != nil {
			t.Error(err)
		}

		if res.StatusCode == http.StatusOK {
			t.Error("Response must not be OK:", res.StatusCode)
		}

		if res.Header.Get("content-type") != "application/json" {
			t.Error("Bad content-type:", res.Header.Get("content-type"))
		}

		if !reflect.DeepEqual(expected, actual) {
			t.Error("Bad response data:", string(respData))
		}
	})

}
