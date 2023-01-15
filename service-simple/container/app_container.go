package container

import (
	"expero_service/database/connection"
	"expero_service/repository/mysql"
	"expero_service/repository/repo_interface"
	"log"
)

// контейнер зависимостей в приложении
type AppInterface interface {
	BoxContentRepo() repo_interface.BoxContentRepoInterface
	ProductRepo() repo_interface.ProductRepoInterface
	Logger() *log.Logger
}

type AppContainer struct {
	productRepo    repo_interface.ProductRepoInterface
	boxContentRepo repo_interface.BoxContentRepoInterface
	logger         *log.Logger
}

func (container *AppContainer) Logger() *log.Logger {
	return container.logger
}

func (container *AppContainer) BoxContentRepo() repo_interface.BoxContentRepoInterface {
	return container.boxContentRepo
}

func (container *AppContainer) ProductRepo() repo_interface.ProductRepoInterface {
	return container.productRepo
}

func NewAppContainer() *AppContainer {
	container := AppContainer{}
	container.productRepo = mysql.NewProductRepo(connection.DB())
	container.boxContentRepo = mysql.NewBoxContentRepo(connection.DB())
	container.logger = log.Default()
	return &container
}

var Container AppInterface

func CreateDefault() {
	Container = NewAppContainer()
}
