package support

import (
	"context"
	"expero_service/container"
	"expero_service/models"
	"expero_service/repository/repo_interface"
	"log"
	"time"
)

var default_products = []models.T_Product{
	{Name: "Продукт1", GTIN: "04603988000001", MaxInBox: 4},
	{Name: "Продукт2", GTIN: "04603988000002", MaxInBox: 48},
	{Name: "Продукт3", GTIN: "04603988000003", MaxInBox: 180},
	{Name: "Продукт4", GTIN: "04603988000004", MaxInBox: 360},
	{Name: "Продукт5", GTIN: "04603988000005", MaxInBox: 18},
	{Name: "Продукт6", GTIN: "04603988000006", MaxInBox: 36},
	{Name: "Продукт7", GTIN: "04603988000007", MaxInBox: 15},
	{Name: "Продукт8", GTIN: "04603988000008", MaxInBox: 90},
	{Name: "Продукт9", GTIN: "04603988000009", MaxInBox: 144},
}

var default_box_content = []models.T_BoxRec{
	{SGTIN: "04603988000002IE9HALA4IBIH1", SSCC: "000000000000000001"},
	{SGTIN: "04603988000002JE91ALA4H5J18", SSCC: "000000000000000001"},
	{SGTIN: "04603988000002BE94ALA512B4H", SSCC: "000000000000000001"},
}

func Seed(app container.AppInterface) {
	app.DBService().Open()
	ctx := context.TODO()
	log.Println("Заполняем БД...")
	SeedProduct(ctx, app.ProductRepo())
}

func SeedForTests(app container.AppInterface) {
	app.DBService().Open()
	ctx := context.TODO()
	SeedProduct(ctx, app.ProductRepo())
	SeedBoxContent(ctx, app.BoxContentRepo())
}

func SeedProduct(ctx context.Context, repo repo_interface.ProductRepoInterface) {
	for _, product := range default_products {
		err := repo.PersistProduct(ctx, product)
		if err != nil {
			panic(err)
		}
	}
}

func SeedBoxContent(ctx context.Context, repo repo_interface.BoxContentRepoInterface) {
	err := repo.PersistBoxContent(ctx, models.T_SSCC("000000000000000001"), models.T_GTIN("04603988000002"), time.Now(), default_box_content)
	if err != nil {
		panic(err)
	}
}
