package http

import (
	"errors"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func validationDetails(err error) map[string]string {
	details := map[string]string{}
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		for _, fe := range ve {
			details[fe.Field()] = fe.Tag()
		}
	}
	return details
}
