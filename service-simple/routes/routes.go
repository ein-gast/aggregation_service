package routes

import (
	"expero_service/controllers"
	"expero_service/monitoring"

	"github.com/go-chi/chi/v5"
)

func NewChiRoutes() chi.Router {
	server := chi.NewRouter()
	server.Get("/", controllers.HomePage)
	server.Handle("/metrics", monitoring.GetPrometehusHttpHandler())
	server.Post("/box/put-pack", controllers.WraphandlerByMetricsMiddleware(controllers.BoxPutPack))
	server.Post("/box/list-by-sgtin", controllers.BoxListBySGTIN)
	server.Post("/pack/list-by-gtin", controllers.PackListByGTIN)
	return server
}
