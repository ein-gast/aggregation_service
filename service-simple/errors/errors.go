package errors

import "errors"

var ERR_UNIMPLEMENTED = errors.New(`WIP: UNIMPLEMENTED`)

var ERR_INVALID_INPUT = errors.New(`Ввод не прошел валидацию`)

var ERR_AGGR_1_SSCC_BOX_DUPLICATE = errors.New(`1. Не может быть нескольких коробок с одинаковым SSCC`)
var ERR_AGGR_2_SSCC_PACKS_DUPLICATE = errors.New(`2. Одна и та же пачка может быть агрегирована только в одну коробку`)
var ERR_AGGR_3_BOX_MULIPLE_GTINS = errors.New(`3. В одну коробку можно упаковывать только пачки с одинаковым GTIN`)
var ERR_AGGR_4_PROD_CNT_OVERFLOW = errors.New(`4. В одну коробку можно упаковать только N штук пачек, где N задается в справочнике продуктов`)
var ERR_AGGR_5_UNKNOWN_GTIN = errors.New(`5. Нельзя агрегировать пачки с неизвестным GTIN`)

var ERR_DB_NOTFOUND = errors.New(`Объект отсутсвует в БД`)

func GetErrorCode(err error) int {
	switch err {
	case ERR_AGGR_1_SSCC_BOX_DUPLICATE:
		return 1
	case ERR_AGGR_2_SSCC_PACKS_DUPLICATE:
		return 2
	case ERR_AGGR_3_BOX_MULIPLE_GTINS:
		return 3
	case ERR_AGGR_4_PROD_CNT_OVERFLOW:
		return 4
	case ERR_AGGR_5_UNKNOWN_GTIN:
		return 5
	default:
		return 999
	}
}
