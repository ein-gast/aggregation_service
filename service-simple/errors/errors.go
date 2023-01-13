package errors

import "errors"

var ERR_UNIMPLEMENTED = errors.New(`WIP: UNIMPLEMENTED`)

var ERR_INVALID_INPUT = errors.New(`Ввод не прошел валидацию`)

var ERR_AGGR_SSCC1 = errors.New(`1. Не может быть нескольких коробок с одинаковым SSCC`)
var ERR_AGGR_SSCC2 = errors.New(`2. Одна и та же пачка может быть агрегирована только в одну коробку`)
var ERR_AGGR_GTIN1 = errors.New(`3. В одну коробку можно упаковывать только пачки с одинаковым GTIN`)
var ERR_AGGR_PRODCNT = errors.New(`4. В одну коробку можно упаковать только N штук пачек, где N задается в справочнике продуктов`)
var ERR_AGGR_GTIN2 = errors.New(`5. Нельзя агрегировать пачки с неизвестным GTIN`)

var ERR_DB_NOTFOUND = errors.New(`Объект отсутсвует в БД`)
