package routes

import (
	"context"
	"expero_service/container"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewChiRoutes(t *testing.T) {
	testApp := container.CreateTesting()

	// smoke test
	t.Run("Requesting main page", func(t *testing.T) {
		server := NewChiRoutes(context.Background(), testApp)
		ts := httptest.NewServer(server)
		defer ts.Close()

		res, err := http.Get(ts.URL)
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

		if "SERVICE SIMPLE\n" != string(respData) {
			log.Println()
			t.Error("Bad response data:", string(respData))
		}
	})
}
