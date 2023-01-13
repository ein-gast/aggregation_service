package controllers

import (
	"encoding/json"
	"expero_service/configs"
	"expero_service/database"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// Входные данные:
// POST application/json:
// ["04603988000001IE9HALA4IBIH1", "04603988000001JE91ALA4H5J18", "04603988000001BE94ALA512B4H"]

// Выходные данные:
// application/json
// {"04603988000001IE9HALA4IBIH1": "000000000000000001", "04603988000001JE91ALA4H5J18": "000000000000000001", "04603988000001BE94ALA512B4H": null}

func TestBoxListBySGTIN(t *testing.T) {
	configs.Init()
	database.Fresh()
	database.Connect()
	database.SeedProduct()
	database.SeedBoxContent()

	t.Run("Successfull box list", func(t *testing.T) {
		req := strings.NewReader(`["04603988000002IE9HALA4IBIH1", "04603988000002JE91ALA4H5J18", "04603988000001BE94ALA512B4H"]`)
		expected := map[string]interface{}{
			"04603988000002IE9HALA4IBIH1": "000000000000000001",
			"04603988000002JE91ALA4H5J18": "000000000000000001",
			"04603988000001BE94ALA512B4H": nil,
		}

		ts := httptest.NewServer(http.HandlerFunc(BoxListBySGTIN))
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

		if !reflect.DeepEqual(expected, actual) {
			log.Println()
			t.Error("Bad response data: ", string(respData))
		}

	})

	t.Run("Failed on validation", func(t *testing.T) {
		req := strings.NewReader(`["04603988000002", "04603988000003"]`)
		// expected := map[string]interface{}{"ok": false, "error": errors.ERR_INVALID_INPUT.Error(), "error_code": float64(1)}

		ts := httptest.NewServer(http.HandlerFunc(BoxListBySGTIN))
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

		// if !reflect.DeepEqual(expected, actual) {
		// 	t.Error("Bad response data:", string(respData))
		// }

	})

}
