package application

import (
	"context"
	"encoding/json"
	"github.com/example/feature-config-service/internal/domain"
)

func (s *Service) ImportProject(ctx context.Context, data []byte) error {
	var in Export
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if err := s.CreateProject(ctx, in.Project); err != nil {
		return err
	}
	for _, e := range in.Environments {
		if err := s.CreateEnvironment(ctx, e); err != nil {
			return err
		}
	}
	for _, f := range in.Flags {
		if err := s.CreateFlag(ctx, f); err != nil {
			return err
		}
	}
	return nil
}
func DecodeFlag(data []byte) (domain.Flag, error) {
	var f domain.Flag
	err := json.Unmarshal(data, &f)
	return f, err
}
