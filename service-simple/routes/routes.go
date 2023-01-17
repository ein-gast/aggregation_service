package routes

import (
	"context"
	"expero_service/container"
	"expero_service/controllers"
	"expero_service/monitoring"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func NewChiRoutes(ctx context.Context, app container.AppInterface) http.Handler {
	server := chi.NewRouter()

	// server.Use(withContextMiddleware(ctx))
	server.Get("/", controllers.HomePage)
	server.Handle("/metrics", monitoring.GetPrometehusHttpHandler())
	server.Handle("/livez", app.ServiceStatus().Handler())
	server.Handle("/readyz", app.ServiceStatus().Handler())
	server.Handle("/healthz", app.ServiceStatus().Handler())

	apiv0 := chi.NewRouter()
	ucont := app.UseCaseContainer()
	// API
	apiv0.Post("/box/put-pack", controllers.HandleWithContainer(controllers.BoxPutPack, ucont))
	apiv0.Post("/box/list-by-sgtin", controllers.HandleWithContainer(controllers.BoxListBySGTIN, ucont))
	apiv0.Post("/pack/list-by-gtin", controllers.HandleWithContainer(controllers.PackListByGTIN, ucont))
	// monitoring

	server.Mount("/api/v0/", apiv0)
	return withContextMiddleware(ctx)(server)
}

type contextHander struct {
	ctx  context.Context
	next http.Handler
}

func (h *contextHander) ServeHTTP(res http.ResponseWriter, req *http.Request) {
	h.next.ServeHTTP(res, req.WithContext(h.ctx))
}

func withContextMiddleware(ctx context.Context) func(server http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return &contextHander{ctx: ctx, next: next}
	}
}
