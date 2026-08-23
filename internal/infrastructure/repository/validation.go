package repository

import (
	"fmt"
	"github.com/example/feature-config-service/internal/domain"
)

func validateProject(p domain.Project) error {
	if p.ID == "" || p.Name == "" {
		return fmt.Errorf("%w: invalid project", domain.ErrInvalid)
	}
	return nil
}
func validateEnvironment(e domain.Environment) error {
	if e.ID == "" || e.ProjectID == "" || e.Name == "" {
		return fmt.Errorf("%w: invalid environment", domain.ErrInvalid)
	}
	return nil
}
func validateFlag(f domain.Flag) error { return f.Validate() }
func validateVersion(v domain.Version, t domain.ValueType) error {
	if err := v.Validate(t); err != nil {
		return fmt.Errorf("version validation failed: %v", err)
	}
	return nil
}
