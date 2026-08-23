package application

import (
	"fmt"
	"github.com/example/feature-config-service/internal/domain"
	"strings"
)

func ValidateIdentifier(value, name string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return fmt.Errorf("%w: %s is required", domain.ErrInvalid, name)
	}
	if len(value) > 128 {
		return fmt.Errorf("%w: %s too long", domain.ErrInvalid, name)
	}
	for _, r := range value {
		if r == '/' || r == '\\' || r == ' ' {
			return fmt.Errorf("%w: %s contains invalid character", domain.ErrInvalid, name)
		}
	}
	return nil
}
func ValidateKey(key string) error { return ValidateIdentifier(key, "key") }
func ValidateProjectInput(id, name string) error {
	if e := ValidateIdentifier(id, "project id"); e != nil {
		return e
	}
	return ValidateIdentifier(name, "project name")
}
func ValidateEnvironmentInput(id, p, name string) error {
	if e := ValidateIdentifier(id, "environment id"); e != nil {
		return e
	}
	if e := ValidateIdentifier(p, "project id"); e != nil {
		return e
	}
	return ValidateIdentifier(name, "environment name")
}
