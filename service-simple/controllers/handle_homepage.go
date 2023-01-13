package controllers

import (
	"net/http"
)

func HomePage(res http.ResponseWriter, req *http.Request) {
	res.Header().Add("content-type", "text/plain")
	res.WriteHeader(http.StatusOK)

	res.Write([]byte("SERVICE SIMPLE\n"))
}
