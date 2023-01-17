package controllers

import (
	usecase "expero_service/use-cases"
	"net/http"
)

func HandleWithContainer(controller func(http.ResponseWriter, *http.Request, usecase.UseCaseContainer), c usecase.UseCaseContainer) http.HandlerFunc {
	return func(res http.ResponseWriter, req *http.Request) { controller(res, req, c) }
}
