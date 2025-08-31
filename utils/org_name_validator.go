package utils

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

var orgNameRegex = regexp.MustCompile(`^[\p{L}0-9\s\-\.'&\,]+$`)

func orgNameValidation(fl validator.FieldLevel) bool {
	name := strings.TrimSpace(fl.Field().String())
	if len(name) < 2 || len(name) > 100 {
		return false
	}
	return orgNameRegex.MatchString(name)
}

func RegisterValidators() error {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		if err := v.RegisterValidation("orgname", orgNameValidation); err != nil {
			return fmt.Errorf("failed to register orgname validator: %w", err)
		}
	}
	return nil
}
