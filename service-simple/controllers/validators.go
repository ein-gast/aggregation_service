package controllers

import (
	"expero_service/models"
	"log"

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

func validateSGTIN(fl validator.FieldLevel) bool {
	return models.IsValidSGTIN(fl.Field().Interface().(models.T_SGTIN))
}

func validateSSCC(fl validator.FieldLevel) bool {
	return models.IsValidSSCC(fl.Field().Interface().(models.T_SSCC))
}

func validateGTIN(fl validator.FieldLevel) bool {
	return models.IsValidGTIN(fl.Field().Interface().(models.T_GTIN))
}

func validateRFC3339(fl validator.FieldLevel) bool {
	return models.IsValidRFC3339(fl.Field().String())
}

func validateSGTINArray(fl validator.FieldLevel) bool {
	return models.IsValidSGTINArray(fl.Field().Interface().([]models.T_SGTIN))
}
