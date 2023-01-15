package routes

import (
	"expero_service/container"
	"expero_service/controllers"
	"expero_service/monitoring"

	"github.com/go-chi/chi/v5"
)

func NewChiRoutes(app container.AppInterface) chi.Router {
	server := chi.NewRouter()
	server.Get("/", controllers.HomePage)
	// API
	server.Post("/box/put-pack", controllers.BoxPutPack)
	server.Post("/box/list-by-sgtin", controllers.BoxListBySGTIN)
	server.Post("/pack/list-by-gtin", controllers.PackListByGTIN)
	// monitoring
	server.Handle("/metrics", monitoring.GetPrometehusHttpHandler())
	server.Handle("/livez", app.ServiceStatus().Handler())
	server.Handle("/readyz", app.ServiceStatus().Handler())
	server.Handle("/healthz", app.ServiceStatus().Handler())
	return server
}
