package container

import (
	"expero_service/configs"
	"expero_service/database/connection"
	"expero_service/monitoring"
	"expero_service/repository/mysql"
	"expero_service/repository/repo_interface"
	usecase "expero_service/use-cases"
	"log"
)

// контейнер зависимостей в приложении
type AppInterface interface {
	Config() configs.Params
	DBService() connection.DBServiceInterface
	BoxContentRepo() repo_interface.BoxContentRepoInterface
	ProductRepo() repo_interface.ProductRepoInterface
	ServiceStatus() monitoring.ServiceSatatusInterface
	Logger() *log.Logger
	UseCaseContainer() usecase.UseCaseContainer
}

type AppContainer struct {
	config         configs.Params
	dbService      connection.DBServiceInterface
	productRepo    repo_interface.ProductRepoInterface
	boxContentRepo repo_interface.BoxContentRepoInterface
	statusService  monitoring.ServiceSatatusInterface
	logger         *log.Logger
	usecaseCont    usecase.UseCaseContainer
}

func (container *AppContainer) Config() configs.Params {
	return container.config
}

func (container *AppContainer) DBService() connection.DBServiceInterface {
	return container.dbService
}

func (container *AppContainer) Logger() *log.Logger {
	return container.logger
}

func (container *AppContainer) BoxContentRepo() repo_interface.BoxContentRepoInterface {
	return container.boxContentRepo
}

func (container *AppContainer) ServiceStatus() monitoring.ServiceSatatusInterface {
	return container.statusService
}

func (container *AppContainer) ProductRepo() repo_interface.ProductRepoInterface {
	return container.productRepo
}

func (container *AppContainer) UseCaseContainer() usecase.UseCaseContainer {
	return container.usecaseCont
}

func NewAppContainer() *AppContainer {
	container := AppContainer{}
	config := configs.LoadParams()

	container.config = config
	container.dbService = connection.NewDbService(config.MYSQL_HOST, config.MYSQL_PORT, config.MYSQL_DATABASE, config.MYSQL_USER, config.MYSQL_PASSWORD)
	container.productRepo = mysql.NewProductRepo(container.dbService)
	container.boxContentRepo = mysql.NewBoxContentRepo(container.dbService)
	container.statusService = &monitoring.ServiceSatatus{}
	container.logger = log.Default()
	container.usecaseCont = usecase.NewUseCaseContainer(container.productRepo, container.boxContentRepo)

	return &container
}

func CreateDefault() AppInterface {
	return NewAppContainer()
}

func CreateTesting() AppInterface {
	return NewAppContainer()
}
