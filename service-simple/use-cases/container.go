package usecase

import "expero_service/repository/repo_interface"

// контейнер зависимостей use-case-ов
type UseCaseContainer struct {
	boxRepo     repo_interface.BoxContentRepoInterface
	productRepo repo_interface.ProductRepoInterface
}

func NewUseCaseContainer(productRepo repo_interface.ProductRepoInterface, boxRepo repo_interface.BoxContentRepoInterface) UseCaseContainer {
	return UseCaseContainer{
		productRepo: productRepo,
		boxRepo:     boxRepo,
	}
}
