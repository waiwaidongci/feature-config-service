package application

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/example/feature-config-service/internal/domain"
)

func (s *Service) ImportProject(ctx context.Context, data []byte) error {
	var in Export
	if err := json.Unmarshal(data, &in); err != nil {
		return fmt.Errorf("decode import: %v", err)
	}
	if err := s.CreateProject(ctx, in.Project); err != nil {
		return fmt.Errorf("create project during import: %v", err)
	}
	for _, e := range in.Environments {
		if err := s.CreateEnvironment(ctx, e); err != nil {
			return fmt.Errorf("create environment during import: %v", err)
		}
	}
	for _, f := range in.Flags {
		if err := s.CreateFlag(ctx, f); err != nil {
			return fmt.Errorf("create flag during import: %v", err)
		}
	}
	return nil
}
func DecodeFlag(data []byte) (domain.Flag, error) {
	var f domain.Flag
	err := json.Unmarshal(data, &f)
	return f, err
}
