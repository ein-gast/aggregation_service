package container

import (
	"expero_service/database"
	"log"
)

// контейнер зависимостей в приложении
type App interface {
	ProductRepo() database.ProductRepo
	BoxContentRepo() database.BoxContentRepo
	Logger() log.Logger
}

type AppContainer struct {
	productRepo    *database.ProductRepo
	boxContentRepo *database.BoxContentRepo
	logger         *log.Logger
}

func (container *AppContainer) Logger() *log.Logger {
	return container.logger
}

func (container *AppContainer) BoxContentRepo() *database.BoxContentRepo {
	return container.boxContentRepo
}

func (container *AppContainer) ProductRepo() *database.ProductRepo {
	return container.productRepo
}

func NewAppContainer() *AppContainer {
	container := AppContainer{}
	container.productRepo = database.NewProductRepo()
	container.boxContentRepo = database.NewBoxContentRepo()
	container.logger = log.Default()
	return &container
}
