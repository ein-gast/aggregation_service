package database

import "time"

// GTIN - уникальный код продукта (14 цифр, \d{14})
// SSCC - уникальный транспортный номер коробки (18 цифр, \d{18})
// SGTIN - уникальный номер пачки (27 символов) состоящий из GTIN (14 цифр, \d{14}) и серийного номера пачки (13 цифр или латинских букв, [\da-zA-Z]+)

type T_OpID uint
type T_GTIN string
type T_ProductName string
type T_SSCC string
type T_SGTIN string
type T_Suffix string

type T_Product struct {
	Name     T_ProductName
	GTIN     T_GTIN
	MaxInBox uint
}

type T_Operation struct {
	SSCC      T_SSCC
	GTIN      T_GTIN
	CreatedAt time.Time
}

type T_BoxRec struct {
	SSCC  T_SSCC
	SGTIN T_SGTIN
}

func FromSGTIN(sgtin T_SGTIN) (T_GTIN, T_Suffix) {
	return T_GTIN(sgtin[0:14]), T_Suffix(sgtin[14:])
}
