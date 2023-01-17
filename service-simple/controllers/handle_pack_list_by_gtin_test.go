package controllers

import (
	"expero_service/container"
	"expero_service/database/support"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Входные данные:
// POST application/json:
// {"gtin": "04603988000001"}

// Выходные данные:
// text/csv:
// 04603988000001IE9HALA4IBIH1,000000000000000001
// 04603988000001JE91ALA4H5J18,000000000000000001
// 04603988000001KE91ALA517K1J,000000000000000001
// 046039880000015E9FALA4L95F8,000000000000000001

func TestPackListByGTIN(t *testing.T) {
	testApp := container.CreateTesting()
	testUserContainer := testApp.UseCaseContainer()
	//
	support.Fresh(testApp.DBService())
	support.SeedForTests(testApp)

	t.Run("Simple data request", func(t *testing.T) {
		req := strings.NewReader(`{"gtin": "04603988000002"}`)
		expected := "" +
			"04603988000002BE94ALA512B4H,000000000000000001\n" +
			"04603988000002IE9HALA4IBIH1,000000000000000001\n" +
			"04603988000002JE91ALA4H5J18,000000000000000001\n"

		ts := httptest.NewServer(HandleWithContainer(PackListByGTIN, testUserContainer))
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

		if res.StatusCode != http.StatusOK {
			t.Error("Bad response code:", res.StatusCode)
		}

		if res.Header.Get("content-type") != "text/plain" {
			t.Error("Bad content-type:", res.Header.Get("content-type"))
		}

		if expected != string(respData) {
			log.Println()
			t.Error("Bad response data:", string(respData))
		}

	})

	t.Run("Simple empty request", func(t *testing.T) {
		req := strings.NewReader(`{"gtin": "04603988000003"}`)
		expected := ""

		ts := httptest.NewServer(HandleWithContainer(PackListByGTIN, testUserContainer))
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

		if res.StatusCode != http.StatusOK {
			t.Error("Bad response code:", res.StatusCode)
		}

		if res.Header.Get("content-type") != "text/plain" {
			t.Error("Bad content-type:", res.Header.Get("content-type"))
		}

		if expected != string(respData) {
			log.Println()
			t.Error("Bad response data:", string(respData))
		}

	})

}
