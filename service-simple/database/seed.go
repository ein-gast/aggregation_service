package database

import (
	"log"
	"time"
)

var default_products = []T_Product{
	{"Продукт1", "04603988000001", 4},
	{"Продукт2", "04603988000002", 48},
	{"Продукт3", "04603988000003", 180},
	{"Продукт4", "04603988000004", 360},
	{"Продукт5", "04603988000005", 18},
	{"Продукт6", "04603988000006", 36},
	{"Продукт7", "04603988000007", 15},
	{"Продукт8", "04603988000008", 90},
	{"Продукт9", "04603988000009", 144},
}

var default_box_content = []T_BoxRec{
	{SGTIN: "04603988000002IE9HALA4IBIH1", SSCC: "000000000000000001"},
	{SGTIN: "04603988000002JE91ALA4H5J18", SSCC: "000000000000000001"},
	{SGTIN: "04603988000002BE94ALA512B4H", SSCC: "000000000000000001"},
}

func Seed() {
	log.Println("Заполняем БД...")
	SeedProduct()
}

func SeedProduct() {
	repo := NewProductRepo()

	tx, err := DB().Begin()
	if err != nil {
		panic(err)
	}
	for _, product := range default_products {
		err := repo.PersistProduct(product)
		if err != nil {
			panic(err)
		}
	}
	tx.Commit()
	if err != nil {
		panic(err)
	}
}

func SeedBoxContent() {
	repo := NewBoxContentRepo()

	err := repo.PersistBoxContent(T_SSCC("000000000000000001"), T_GTIN("04603988000002"), time.Now(), default_box_content)
	if err != nil {
		panic(err)
	}
}
