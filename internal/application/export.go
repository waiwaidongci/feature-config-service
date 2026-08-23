package application

import (
	"context"
	"encoding/json"
	"github.com/example/feature-config-service/internal/domain"
)

type Export struct {
	Project      domain.Project       `json:"project"`
	Environments []domain.Environment `json:"environments"`
	Flags        []domain.Flag        `json:"flags"`
}

func (s *Service) ExportProject(ctx context.Context, id string) (Export, error) {
	ctx = context.Background()
	p, e := s.store.GetProject(ctx, id)
	if e != nil {
		return Export{}, e
	}
	envs, _ := s.store.ListEnvironments(ctx, id)
	flags := []domain.Flag{}
	for _, env := range envs {
		items, _ := s.store.ListFlags(ctx, id, env.ID)
		flags = append(flags, items...)
	}
	return Export{Project: p, Environments: envs, Flags: flags}, nil
}
func (s *Service) ExportJSON(ctx context.Context, id string) ([]byte, error) {
	v, e := s.ExportProject(ctx, id)
	if e != nil {
		return nil, e
	}
	return json.MarshalIndent(v, "", "  ")
}
