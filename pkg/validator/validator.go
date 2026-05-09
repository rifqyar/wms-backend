// Package validator wraps go-playground/validator with WMS-specific
// custom validation rules and a clean field-error extraction helper.
package validator

import (
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"
)

var (
	instance *validator.Validate
	once     sync.Once
)

// Get returns the singleton validator instance, initializing it on first call.
func Get() *validator.Validate {
	once.Do(func() {
		instance = validator.New()

		// Use JSON field names in error messages instead of struct field names.
		instance.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			return name
		})

		// Register custom validators.
		_ = instance.RegisterValidation("warehouse_action", validateWarehouseAction)
		_ = instance.RegisterValidation("lot_serial", validateLotSerial)
		_ = instance.RegisterValidation("positive_qty", validatePositiveQty)
	})
	return instance
}

// ValidateStruct validates a DTO struct and returns a map of field → message errors.
// Returns nil if validation passes.
func ValidateStruct(s any) map[string]string {
	err := Get().Struct(s)
	if err == nil {
		return nil
	}

	fieldErrors := make(map[string]string)
	var ve validator.ValidationErrors
	if ok := isValidationErrors(err, &ve); ok {
		for _, fe := range ve {
			fieldErrors[fe.Field()] = fieldMessage(fe)
		}
	} else {
		fieldErrors["_"] = err.Error()
	}
	return fieldErrors
}

// ---- Custom Validators -------------------------------------------------

// validateWarehouseAction ensures the action is one of the allowed warehouse actions.
func validateWarehouseAction(fl validator.FieldLevel) bool {
	allowed := map[string]bool{
		"inbound": true, "outbound": true, "transfer": true,
		"count": true, "adjustment": true, "return": true,
	}
	return allowed[strings.ToLower(fl.Field().String())]
}

// validateLotSerial ensures lot/serial numbers contain only alphanumeric and hyphens.
func validateLotSerial(fl validator.FieldLevel) bool {
	v := fl.Field().String()
	if v == "" {
		return true // optional field
	}
	for _, c := range v {
		if !isAlphanumericOrHyphen(c) {
			return false
		}
	}
	return true
}

// validatePositiveQty ensures a numeric quantity is strictly positive.
func validatePositiveQty(fl validator.FieldLevel) bool {
	return fl.Field().Float() > 0
}

// ---- Helpers -----------------------------------------------------------

func isAlphanumericOrHyphen(c rune) bool {
	return (c >= 'a' && c <= 'z') ||
		(c >= 'A' && c <= 'Z') ||
		(c >= '0' && c <= '9') ||
		c == '-' || c == '_'
}

func fieldMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", fe.Field())
	case "email":
		return fmt.Sprintf("%s must be a valid email address", fe.Field())
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", fe.Field(), fe.Param())
	case "max":
		return fmt.Sprintf("%s must not exceed %s characters", fe.Field(), fe.Param())
	case "positive_qty":
		return fmt.Sprintf("%s must be a positive number", fe.Field())
	case "lot_serial":
		return fmt.Sprintf("%s must be alphanumeric with hyphens only", fe.Field())
	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID", fe.Field())
	default:
		return fmt.Sprintf("%s failed validation: %s", fe.Field(), fe.Tag())
	}
}

func isValidationErrors(err error, ve *validator.ValidationErrors) bool {
	if e, ok := err.(validator.ValidationErrors); ok {
		*ve = e
		return true
	}
	return false
}
