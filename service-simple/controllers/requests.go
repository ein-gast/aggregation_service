package controllers

import (
	"expero_service/database"
	"log"
	"regexp"

	"github.com/go-playground/validator"
)

var validate *validator.Validate

func init() {
	validate = validator.New()
	if err := validate.RegisterValidation("sgtins", validateSGTINArray); err != nil {
		log.Fatalf("unable to register custom validator: %s\n", err.Error())
	}
	if err := validate.RegisterValidation("sgtin", validateSGTIN); err != nil {
		log.Fatalf("unable to register custom validator: %s\n", err.Error())
	}
	if err := validate.RegisterValidation("sscc", validateSSCC); err != nil {
		log.Fatalf("unable to register custom validator: %s\n", err.Error())
	}
	if err := validate.RegisterValidation("gtin", validateGTIN); err != nil {
		log.Fatalf("unable to register custom validator: %s\n", err.Error())
	}
	if err := validate.RegisterValidation("rfc3339", validateRFC3339); err != nil {
		log.Fatalf("unable to register custom validator: %s\n", err.Error())
	}
}

func ValidateInput(input interface{}) error {
	err := validate.Struct(input)
	if err != nil {
		if _, ok := err.(*validator.InvalidValidationError); ok {
			return err
		}
		return err
	}
	return nil
}

func validateSGTINArray(fl validator.FieldLevel) bool {
	data := fl.Field().Interface().([]database.T_SGTIN)
	reg := regexp.MustCompile(`^\d{14}[\da-zA-Z]{13}$`)
	for _, sgtin := range data {
		if !reg.Match([]byte(sgtin)) {
			return false
		}
	}
	return true
}

func validateSGTIN(fl validator.FieldLevel) bool {
	data := fl.Field().Interface().(database.T_SGTIN)
	reg := regexp.MustCompile(`^\d{14}[\da-zA-Z]{13}$`)
	return reg.Match([]byte(data))
}

func validateSSCC(fl validator.FieldLevel) bool {
	data := fl.Field().Interface().(database.T_SSCC)
	reg := regexp.MustCompile(`^\d{18}$`)
	return reg.Match([]byte(data))
}

func validateGTIN(fl validator.FieldLevel) bool {
	data := fl.Field().Interface().(database.T_GTIN)
	reg := regexp.MustCompile(`^\d{14}$`)
	return reg.Match([]byte(data))
}

func validateRFC3339(fl validator.FieldLevel) bool {
	data := fl.Field().String()
	reg := regexp.MustCompile(`^([0-9]+)-(0[1-9]|1[012])-(0[1-9]|[12][0-9]|3[01])[Tt]([01][0-9]|2[0-3]):([0-5][0-9]):([0-5][0-9]|60)(\.[0-9]+)?(([Zz])|([\+|\-]([01][0-9]|2[0-3]):[0-5][0-9]))$`)
	return reg.Match([]byte(data))
}
