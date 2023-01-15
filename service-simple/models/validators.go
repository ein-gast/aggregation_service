package models

import (
	"regexp"
)

var regSGTIN = regexp.MustCompile(`^\d{14}[\da-zA-Z]{13}$`)
var regGTIN = regexp.MustCompile(`^\d{14}$`)
var regSSCC = regexp.MustCompile(`^\d{18}$`)
var regRFC3339 = regexp.MustCompile(`^([0-9]+)-(0[1-9]|1[012])-(0[1-9]|[12][0-9]|3[01])[Tt]([01][0-9]|2[0-3]):([0-5][0-9]):([0-5][0-9]|60)(\.[0-9]+)?(([Zz])|([\+|\-]([01][0-9]|2[0-3]):[0-5][0-9]))$`)

func IsValidSGTIN(data T_SGTIN) bool {
	return regSGTIN.Match([]byte(data))
}

func IsValidSSCC(data T_SSCC) bool {
	return regSSCC.Match([]byte(data))
}

func IsValidGTIN(data T_GTIN) bool {
	return regGTIN.Match([]byte(data))
}

func IsValidRFC3339(data string) bool {
	return regRFC3339.Match([]byte(data))
}

func IsValidSGTINArray(data []T_SGTIN) bool {
	for _, sgtin := range data {
		if !IsValidSGTIN(sgtin) {
			return false
		}
	}
	return true
}
