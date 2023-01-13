package routes

import (
	"expero_service/controllers"

	"github.com/go-chi/chi/v5"
)

func NewChiRoutes() chi.Router {
	server := chi.NewRouter()
	server.Get("/", controllers.HomePage)
	server.Post("/box/put-pack", controllers.BoxPutPack)
	server.Post("/box/list-by-sgtin", controllers.BoxListBySGTIN)
	server.Post("/pack/list-by-gtin", controllers.PackListByGTIN)
	return server
}
